## When to use this page

- You're choosing between the gorilla/websocket and gobwas/ws backends.
- You want to wrap a websocket library that isn't built-in.
- You need to set HTTP-level options (handshake timeout, buffer sizes, compression, origin check).

## What an Upgrader and Dialer are

Neffos is library-agnostic about the low-level websocket protocol. It defines two function types:

```go
// Server-side: turn an HTTP request into a neffos Socket.
type Upgrader func(w http.ResponseWriter, r *http.Request) (Socket, error)

// Client-side: open a websocket to url and return a neffos Socket.
type Dialer func(ctx context.Context, url string) (Socket, error)
```

Both must return a `neffos.Socket`, which is the small protocol surface neffos uses:

```go
type Socket interface {
    NetConn() net.Conn
    Request() *http.Request
    ReadData(timeout time.Duration) (body []byte, typ MessageType, err error)
    WriteBinary(body []byte, timeout time.Duration) error
    WriteText(body []byte, timeout time.Duration) error
}
```

> The `ReadData` signature returns `(body, typ MessageType, err error)`.

## Built-in backends

Three adapters ship in the repo:

| Backend | Package | Pros | Cons |
|---------|---------|------|------|
| gorilla/websocket | `github.com/kataras/neffos/gorilla` | Mature, widely deployed, more knobs (compression, subprotocols, origin handling). | Slightly higher per-frame allocation than gobwas. |
| gobwas/ws | `github.com/kataras/neffos/gobwas` | Zero-copy frame parsing, lower memory under load. | Smaller community, fewer high-level helpers. |
| coder/websocket | `github.com/kataras/neffos/coder` | Small API, context-based deadlines, actively maintained. | No read limit by default (neffos turns that off anyway); client `RemoteAddr`/`LocalAddr` are placeholders. |

**Default choice: gorilla.** Switch to gobwas if your benchmarks show frame-parsing overhead matters at your scale, or to coder if you prefer its context-based API.

Each subpackage exposes:

- `DefaultUpgrader`, a server-side upgrader with sensible defaults.
- `Upgrader(...)`, wraps a customized upgrader from the underlying library.
- `DefaultDialer`, a client-side dialer with sensible defaults.
- `Dialer(...)`, wraps a customized dialer.

## Server usage

```go
package main

import (
    "log"
    "net/http"

    "github.com/kataras/neffos"
    "github.com/kataras/neffos/gorilla"
)

func main() {
    events := neffos.Events{
        "chat": func(c *neffos.NSConn, msg neffos.Message) error {
            // ...
            return nil
        },
    }

    server := neffos.New(gorilla.DefaultUpgrader, events)
    http.Handle("/echo", server)
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

To customize the upgrader (e.g. allow cross-origin handshakes):

```go
import "github.com/gorilla/websocket"

upgrader := websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool { return true }, // accept any origin
    EnableCompression: true,
}
server := neffos.New(gorilla.Upgrader(upgrader), events)
```

## Client usage

```go
package main

import (
    "context"
    "log"

    "github.com/kataras/neffos"
    "github.com/kataras/neffos/gorilla"
)

func main() {
    events := neffos.Events{
        "chat": func(c *neffos.NSConn, msg neffos.Message) error {
            log.Printf("server says: %s", string(msg.Body))
            return nil
        },
    }

    ctx := context.Background()
    client, err := neffos.Dial(ctx, gorilla.DefaultDialer, "ws://localhost:8080/echo", events)
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    ns, err := client.Connect(ctx, "default")
    if err != nil {
        log.Fatal(err)
    }

    ns.Emit("chat", []byte("Hello!"))
    // ...
}
```

To customize the dialer (e.g. custom headers, TLS config):

```go
import "github.com/gorilla/websocket"

dialer := &websocket.Dialer{ /* ... */ }
header := http.Header{"Authorization": []string{"Bearer token"}}
client, err := neffos.Dial(ctx, gorilla.Dialer(dialer, header), url, events)
```

## Using the coder backend

`coder.DefaultUpgrader` and `coder.DefaultDialer` work as drop-in replacements for the gorilla/gobwas ones:

```go
import "github.com/kataras/neffos/coder"

server := neffos.New(coder.DefaultUpgrader, events)
```

```go
client, err := neffos.Dial(ctx, coder.DefaultDialer, "ws://localhost:8080/echo", events)
```

To customize options, pass `websocket.AcceptOptions` (from `github.com/coder/websocket`, there is no `coder.AcceptOptions`) to `coder.Upgrader`, or `coder.Options` (a type alias for `websocket.DialOptions`) to `coder.Dialer`:

```go
import "github.com/coder/websocket"

server := neffos.New(coder.Upgrader(websocket.AcceptOptions{
    OriginPatterns: []string{"example.com"},
}), events)

client, err := neffos.Dial(ctx, coder.Dialer(&coder.Options{
    HTTPHeader: http.Header{"Authorization": []string{"Bearer token"}},
}), url, events)
```

## Writing a custom backend

Implement `neffos.Socket`, then wrap it in an `Upgrader`/`Dialer` function:

```go
type mySocket struct { /* your fields */ }

func (s *mySocket) NetConn() net.Conn                    { /* ... */ }
func (s *mySocket) Request() *http.Request               { /* ... */ }
func (s *mySocket) ReadData(timeout time.Duration) ([]byte, neffos.MessageType, error) { /* ... */ }
func (s *mySocket) WriteBinary(body []byte, timeout time.Duration) error { /* ... */ }
func (s *mySocket) WriteText(body []byte, timeout time.Duration) error   { /* ... */ }

func myUpgrader(w http.ResponseWriter, r *http.Request) (neffos.Socket, error) {
    // perform handshake using your underlying library
    return &mySocket{ /* ... */ }, nil
}
```

### Optional interfaces

Implement any of these on your `Socket` to get the matching feature for free; without them neffos just skips it:

```go
type SocketCloser interface {
    Close(code int, reason string, timeout time.Duration) error
}

type SocketPinger interface {
    Ping(timeout time.Duration) error
}

type SocketReadLimiter interface {
    SetReadLimit(n int64)
}
```

`SocketCloser` sends a real close frame with a code and reason (see [[Close codes and shutdown|Close-codes-and-shutdown]]). `SocketPinger` backs the heartbeat (`WithTimeout.PingInterval`). `SocketReadLimiter` backs `WithTimeout.MaxMessageSize`. All three backends (`gorilla`, `gobwas`, `coder`) implement all three.

### Wrapping a socket

`Server.Upgrade(w, r, socketWrapper, customIDGen)` is the lower-level entry point behind `ServeHTTP`. It accepts a `socketWrapper func(Socket) Socket` so you can wrap the socket with cross-cutting concerns (logging, metrics, rate limiting) without writing a full backend, and a `customIDGen IDGenerator` that overrides the server's own for this call (pass `nil` to keep it):

```go
conn, err := server.Upgrade(w, r, func(s neffos.Socket) neffos.Socket {
    return &loggingSocket{Socket: s}
}, nil)
```

A wrapper struct that only embeds `neffos.Socket`, like `loggingSocket` above, exposes exactly the five `Socket` methods and nothing else: embedding an interface value does not promote any extra methods the concrete value underneath might have. Since `SocketCloser`, `SocketPinger` and `SocketReadLimiter` are separate, optional interfaces, a wrapper like this silently turns off close codes, the heartbeat and `MaxMessageSize` for every connection it wraps, with no error, because `s.(SocketCloser)` (and the other two) now fail on the wrapper even though the backend socket underneath still implements them. To keep those features, add delegating methods for each one your socket should still support. See the runnable example at `_examples/02-backends/socket-wrapper`, whose `countingSocket` implements all three by forwarding to the wrapped socket when it supports them.

## See also

- [[Authentication|Authentication]], wrapping the upgrader for auth checks
- [[Native messages|Native-messages]], when you don't need the full neffos protocol
- [[Architecture|Architecture]], how `Socket` fits into the connection lifecycle
