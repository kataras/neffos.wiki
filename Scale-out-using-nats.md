This section explains aspects of setting up a Nats server for scaling out.

## Set up

1. Run a NATS server, for example with Docker: `docker run --rm -p 4222:4222 nats:2-alpine`. Or install it from <https://docs.nats.io/running-a-nats-service/introduction/installation>.
2. In the Go import statements add `github.com/kataras/neffos/stackexchange/nats` and use it.

## Use

The first and only required input argument is the URL connection string of the nats server(s). Server addresses are separated by comma `,`. If it's empty it defaults to `"nats://127.0.0.1:4222"`.

The second one is optional and can be used to register various nats client options, such as authentication, see the [available nats.go options](https://pkg.go.dev/github.com/nats-io/nats.go#Option).

The nats StackExchange's client configuration defaults to [nats.go's DefaultOptions](https://pkg.go.dev/github.com/nats-io/nats.go#Options).

```go
import "github.com/kataras/neffos/stackexchange/nats"

// [server := neffos.New...]

exc, err := nats.NewStackExchange("nats://127.0.0.1:4222")
if err != nil {
	// [...]
}
server.UseStackExchange(exc)
```

If you use the same nats server instance for multiple neffos apps, set its `exc.SubjectPrefix` to different values across your apps.

## Subject names

Every neffos server using the same nats server and the same `SubjectPrefix` (default `"neffos"`) shares its broadcasts with the others:

| Message | Subject |
|---------|---------|
| namespace broadcast, and its rooms | `<prefix>.<namespace>` |
| messages sent to one connection (`Message.To`) | `<prefix>.<connID>` |
| `Server.Ask` replies | `<prefix>.ask.<token>` |

The characters nats gives a meaning to in a subject (`.`, `*`, `>` and whitespace) are replaced with `_` in the namespace, the connection ID and the ask token, and an empty namespace becomes `_`. Two namespaces that only differ in those characters, such as `a.b` and `a_b`, share a subject; the only cost is extra traffic, since each server still drops a message for a namespace its connection did not join.

## Shutdown

`StackExchange.Close` drains the subscriber connection (so in-flight messages are delivered before it closes), then closes the publisher connection. It's idempotent: the first call returns the first error seen, later calls return nil. `Server.Close` and `Server.Shutdown` both call it once they've terminated every connection.

## v0.0.25 fixes

The nats stack exchange was rewritten for v0.0.25:

- It now holds exactly two nats connections for its whole life (one to publish, one to subscribe), instead of opening a new connection per websocket connection and per `Ask`.
- `Ask` starts no extra goroutine and opens no extra connection; it uses a synchronous subscription bounded by the caller's context and the connect timeout.
- Subject names are sanitised (`.`, `*`, `>`, space, tab, CR and LF become `_`), so an empty or special-character namespace can no longer panic or produce an invalid subject.
- `Close` is idempotent and actually releases the subscriber and publisher connections (the old code could leak a goroutine per `Ask` that timed out).

## References

* [What is NATS](https://docs.nats.io/nats-concepts/overview)
* [NATS server configuration](https://docs.nats.io/running-a-nats-service/configuration)
