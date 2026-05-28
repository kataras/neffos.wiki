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

> The `ReadData` signature returns `(body, typ MessageType, err error)`. Older docs showed `(body, err)` — that was wrong.

## Built-in backends

Two adapters ship in the repo:

| Backend | Package | Pros | Cons |
|---------|---------|------|------|
| gorilla/websocket | `github.com/kataras/neffos/gorilla` | Mature, widely deployed, more knobs (compression, subprotocols, origin handling). | Slightly higher per-frame allocation than gobwas. |
| gobwas/ws | `github.com/kataras/neffos/gobwas` | Zero-copy frame parsing, lower memory under load. | Smaller community, fewer high-level helpers. |

**Default choice: gorilla.** Switch to gobwas if your benchmarks show frame-parsing overhead matters at your scale.

Each subpackage exposes:

- `DefaultUpgrader` — server-side upgrader with sensible defaults.
- `Upgrader(...)` — wrap a customized upgrader from the underlying library.
- `DefaultDialer` — client-side dialer with sensible defaults.
- `Dialer(...)` — wrap a customized dialer.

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

`Server.Upgrade` also accepts a `socketWrapper func(Socket) Socket` so you can wrap the socket with cross-cutting concerns (logging, metrics, rate limiting) without writing a full backend.

## See also

- [[Authentication|Authentication]] — wrapping the upgrader for auth checks
- [[Native messages|Native-messages]] — when you don't need the full neffos protocol
- [[Architecture|Architecture]] — how `Socket` fits into the connection lifecycle
