## When to use this page

- You want a working example you can copy and run.
- You're not sure which neffos feature to use for your problem.

All examples live at [_examples/](https://github.com/kataras/neffos/tree/master/_examples). Each is self-contained — `cd` into the directory and `go run`.

## The catalog

| Example | What it shows |
|---------|---------------|
| [basic](https://github.com/kataras/neffos/tree/master/_examples/basic) | Minimal echo server + Go client + browser client. Start here. |
| [example](https://github.com/kataras/neffos/tree/master/_examples/example) | Interactive chat-style demo: connect, join a room, exchange messages, leave. |
| [browser](https://github.com/kataras/neffos/tree/master/_examples/browser) | Vanilla browser client paired with a Go server. |
| [native-messages](https://github.com/kataras/neffos/tree/master/_examples/native-messages) | Raw WebSocket frames — no neffos wire format. Useful for interop with non-neffos clients. |
| [protobuf](https://github.com/kataras/neffos/tree/master/_examples/protobuf) | Binary protocol using Protocol Buffers for `Message.Body`. |
| [struct-handler](https://github.com/kataras/neffos/tree/master/_examples/struct-handler) | Methods on a Go struct used as event handlers via `neffos.NewStruct`. |
| [wrap-conns-to-user](https://github.com/kataras/neffos/tree/master/_examples/wrap-conns-to-user) | Attach a user record to each `Conn` via `Conn.Set("user", u)` for auth-aware events. |
| [cronjob](https://github.com/kataras/neffos/tree/master/_examples/cronjob) | Server-side scheduled tasks that broadcast over neffos. |
| [scale-out](https://github.com/kataras/neffos/tree/master/_examples/scale-out) | Multi-instance neffos with Redis and NATS. Pair with [[Scale out|Scale-out]]. |
| [stress-test](https://github.com/kataras/neffos/tree/master/_examples/stress-test) | Synthetic load — server, client, and broadcast variants. |

## Running an example

```sh
git clone https://github.com/kataras/neffos
cd neffos/_examples/basic
go run echo.go server   # in one terminal
go run echo.go client   # in another
```

Most server examples bind to `:8080`. The matching browser examples have a small `index.html` you can open after starting the server.

## JavaScript client

Browser and Node samples for the [neffos.js](https://github.com/kataras/neffos.js) TypeScript client live in [neffos.js/_examples](https://github.com/kataras/neffos.js/tree/master/_examples).

## See also

- [[Getting started|Getting-started]] — the canonical echo walkthrough
- [[Struct handlers|Struct-handlers]] — when to use `NewStruct` instead of `Events`
- [[Scale out|Scale-out]] — clustering pairs with the `scale-out` example
- [[Reconnection|Reconnection]] — the auto-reconnect feature exercised in the browser examples
