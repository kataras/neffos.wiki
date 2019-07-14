This section explains aspects of setting up a Nats server for scaling out.

## Set up

1. Download & Run Nats from <https://nats-io.github.io/docs/nats_server/installation.html>
2. In the Go import statements add `github.com/kataras/neffos/stackexchange/nats` and use it.

## Use

The first and only required input argument is the URL connection string of the nats server(s). Servers addresses are separated by comma `,`. If it's empty then it defaults to `"nats://127.0.0.1:4222"`.

The second one is optional and can be used to register various nats client options, such as authentication, see the [available nats.go options](https://github.com/nats-io/nats.go/blob/6eb6122d3827c87e99b9a095ef3667d5aedf3b37/nats.go#L545-L875).

The nats StackExchange's client configuration defaults to [nats.go DefaultOptions](https://github.com/nats-io/nats.go/blob/6eb6122d3827c87e99b9a095ef3667d5aedf3b37/nats.go#L120-L129).

```go
import "github.com/kataras/neffos/stackexchange/nats"

// [server := neffos.New...]

exc, err := nats.NewStackExchange(":4222")
if err != nil {
	// [...]
}
server.UseStackExchange(exc)
```

If you use the same nats server instance for multiple neffos apps, set its `exc.SubjectPrefix` to different values across your apps.

## References

* [What is Nats](https://nats-io.github.io/docs/developer/concepts/intro.html)
* [Nats Server Configuration](https://nats-io.github.io/docs/nats_server/configuration.html)
