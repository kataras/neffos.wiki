This section explains aspects of setting up a Redis server for scaling out.

## Set up

1. Run a Redis server. The simplest way on any OS, including Windows (with Docker Desktop or WSL2), is:
    ```sh
    docker run --rm -p 6379:6379 redis:7-alpine
    ```
    Without Docker on Windows, see <https://github.com/ServiceStack/redis-windows>.
2. In the Go import statements add `github.com/kataras/neffos/stackexchange/redis` and use it.

## Use

The first input argument is the optional redis client configuration.

The second one is the redis **channel prefix** which messages will be published and connections will be subscribed to.

Setting a channel prefix isolates one neffos app from others that use different channel prefixes.

```go
import "github.com/kataras/neffos/stackexchange/redis"

// [server := neffos.New...]

exc, err := redis.NewStackExchange(redis.Config{}, "MyChatApp")
if err != nil {
	// [...]
}
server.UseStackExchange(exc)
```

## Configure options as needed

Options can be set in the `Config` structure (`go doc ./stackexchange/redis Config`):

| Name | Description | Default |
|------|--------------|---------|
| `Network` | Protocol to use. | `"tcp"` |
| `Addr` | Network address of a single redis instance. Ignored if `Clusters` is not empty. | `"127.0.0.1:6379"` |
| `Clusters` | A list of network addresses for a redis cluster. | `nil` |
| `Password` | A password to connect with. | empty |
| `DialTimeout` | Max time to connect. A value of zero or less is treated as 30 seconds. | 30s |
| `MaxActive` | Size of the connection pool. | 10 |

The exchange is built on `github.com/redis/go-redis/v9`. `Clusters` builds a `redis.ClusterClient`; otherwise it builds a plain `redis.Client`.

## Redis Clustering

Redis Clustering is a method for achieving high availability by using multiple Redis servers. Clustering is supported by the `Clusters []string` configuration field.

## Channel names

Every neffos server using the same redis server and the same channel prefix shares its broadcasts with the others:

| Message | Channel |
|---------|---------|
| namespace broadcast, and its rooms | `<prefix>.<namespace>.` |
| messages sent to one connection (`Message.To`) | `<prefix>.<connID>.` |
| `Server.Ask` replies | `<prefix>.ask.<token>` |

The namespace and connection channel names match earlier neffos versions, so older and newer servers on the same redis still share broadcasts. `Server.Ask` needs every server on v0.0.25 or newer.

## Shutdown

`StackExchange.Close` closes every per-connection subscription and then the redis client. It is idempotent: the first call returns the close error (if any), later calls return nil. You don't call it directly in normal use. `Server.Close` and `Server.Shutdown` both call it once they've terminated every connection, so the redis client shuts down cleanly along with the rest of the server.

## References

* [What is Redis Clustering](https://redis.io/topics/cluster-spec)
* [Redis documentation](https://redis.io)
* [go-redis documentation](https://redis.uptrace.dev/)