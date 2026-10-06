Neffos provides a wrapper of `neffos.Namespaces` and `neffos.Events` structures to deal with custom Read and Write timeouts, a heartbeat and a message size cap. It's [neffos.WithTimeout](https://pkg.go.dev/github.com/kataras/neffos#WithTimeout).

Its outline looks like this:

```go
// WithTimeout completes the `ConnHandler` interface.
// Can be used to register namespaces and events or just events on an empty namespace
// with Read and Write timeouts, a heartbeat and a message size cap.
//
// See `New` and `Dial`.
type WithTimeout struct {
    ReadTimeout  time.Duration
    WriteTimeout time.Duration

    // PingInterval, when above zero, makes the connection ping the remote
    // side every PingInterval and close if no pong arrives within the same
    // interval. It needs a Socket that implements SocketPinger.
    PingInterval time.Duration
    // MaxMessageSize, when above zero, caps the size in bytes of one
    // incoming message. A bigger message closes the connection with
    // CloseMessageTooBig. It needs a Socket that implements SocketReadLimiter.
    MaxMessageSize int64

    Namespaces Namespaces
    Events     Events
}
```

It's easy to set timeouts, instead of `var events = neffos.Namespaces{"namespace": neffos.Events: ...}` you just wrap it with `neffos.WithTimeout` like this:

```go
var events = neffos.WithTimeout {
    ReadTimeout:  60 * time.Second,
    WriteTimeout: 60 * time.Second,

    Namespaces: neffos.Namespaces {
        "namespace": neffos.Events {
            "onMyEvent": func(c *neffos.NSConn, msg neffos.Message) error {
                // [...]
                return nil
            },
        },
    },
}
```

**or** for empty namespace:

```go
var events = neffos.WithTimeout {
    ReadTimeout:  60 * time.Second,
    WriteTimeout: 60 * time.Second,

    Events: neffos.Events {
        "onMyEvent": func(c *neffos.NSConn, msg neffos.Message) error {
            // [...]
            return nil
        },
    },
}
```

```go
websocketServer := neffos.New(gobwas.DefaultUpgrader, events)
```

```go
websocketClient, err := neffos.Dial(
    context.Background(),
    gobwas.DefaultDialer,
    "ws://localhost:8080/echo",
    events,
)
```

Of course you could also provide some timeouts based on what `Upgrader` and `Dialer` implementations are being used on the server and the client respectively. For example, the gorilla `websocket.Upgrader` has a `HandshakeTimeout` field for how long the initial HTTP upgrade may take. It has no `ReadTimeout` or `WriteTimeout` fields of its own; those are read/write deadlines, and `neffos.WithTimeout` is the universal way to set them at the connection handler level (namespaces, events), the same for all three backends.

## Heartbeat

`WithTimeout.PingInterval` (or `Struct.SetPingInterval`) makes the connection ping the remote side every interval and close it if no pong arrives within that same interval. It needs a `Socket` that implements the optional `SocketPinger` interface; `gorilla`, `gobwas` and `coder` all implement it, so the heartbeat works on every backend. Without a `SocketPinger`, or with `PingInterval` at zero (the default), no pings are sent.

```go
events := neffos.WithTimeout{
    PingInterval: 30 * time.Second,
    Namespaces:   namespaces,
}
```

## Message size limit

`WithTimeout.MaxMessageSize` (or `Struct.SetMaxMessageSize`) caps the size in bytes of one incoming message. A bigger message closes the connection with `neffos.CloseMessageTooBig` (1009), and the local side's `Conn.Err()` reports `neffos.ErrMessageTooBig`. It needs a `Socket` that implements the optional `SocketReadLimiter` interface, which `gorilla`, `gobwas` and `coder` all implement. With `MaxMessageSize` at zero (the default) there is no limit.

```go
events := neffos.WithTimeout{
    MaxMessageSize: 1 << 20, // 1MB
    Namespaces:     namespaces,
}
```

See [[Errors]] for `ErrMessageTooBig` and the close codes.

## Detecting timeouts

Two helpers classify an error you get back from `Ask`, `Connect`, `JoinRoom` and the like:

- `neffos.IsTimeoutError(err)` is true for a context deadline, `os.ErrDeadlineExceeded`, or any wrapped `net.Error` whose `Timeout()` returns true.
- `neffos.IsDisconnectError(err)` is true for a close error OR a timeout error, so it is the broader check of the two.

`Conn.Err()` returns the error that closed the connection, or nil while it is open. Pass it to `neffos.CloseStatus` to get the close code, see [[Close codes and shutdown|Close-codes-and-shutdown]].

## Deadlines on blocking calls

Every blocking method that waits for a remote reply, `Conn.Ask`, `NSConn.Ask`, `Conn.Connect`, `Conn.WaitConnect`, `NSConn.Disconnect`, `NSConn.JoinRoom`, `Room.Leave` and so on, takes a `context.Context` as its first argument. Pass a context with a deadline or cancellation to bound how long you wait for that specific call, independently of `ReadTimeout`/`WriteTimeout` or the heartbeat:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

reply, err := nsConn.Ask(ctx, "echo", []byte("ping"))
```

See the runnable example at `_examples/01-getting-started/08-timeouts-and-limits`.
