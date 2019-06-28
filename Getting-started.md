Neffos provides a comprehensive API to work with. Identical API and keywords between server and client sides.

Let's start by building a small echo application between server and a client. Client will send something and server will respond with a prefix of `"echo back: "`.

Supposedly we have both server and client side in the same project (or package).

Create a new `echo.go` file.

```go
package main
```

Import the `neffos` go package and, optionally, the `log` standard go package in order to help us print incoming messages.

```go
import (
    "log"

    "github.com/kataras/neffos"
)
```

## Register events

Incoming events are being captured through callbacks. A callback declaration is a type of `func(*neffos.NSConn, neffos.Message) error`.

Note that in this example, we share the same event's callback across client and server sides, depending on your app's requirements you may want to separate those events.

```go
func onEcho(c *neffos.NSConn, msg neffos.Message) error {
    body := string(msg.Body)
    log.Println(body)

    if !c.Conn.IsClient() {
        // this block will only run on a server-side callback.
        newBody := append([]byte("echo back: "), msg.Body...)
        return neffos.Reply(newBody)
    }

    return nil
}
```

The `neffos.Reply` is just a helper function which writes back to the connection the same incoming `neffos.Message` with a custom body data.

Alternatively you may `Emit` a remote event, depending on your app's needs, this is how:

```go
c.Emit("echo", newBody)
```

Which is the same as:

```go
c.Conn.Write(neffos.Message{Namespace: "v1", Event: "echo", Body: newBody})
```

Callbacks are registered via the `Namespaces & Events` event-driven API. Let's add an `"echo"` event on a namespace called `"v1"`. Note that `Events` can be registered without a namespace but it's highly recommented that you put them under a non-empty namespace for future maintainability.

```go
var events = neffos.Namespaces{
    "v1": neffos.Events{
        "echo": onEcho,
    },
}
```

## Create the Client

A neffos (Go) client expects a compatible `neffos.Dialer` to dial the neffos websocket server.

Among the neffos import statement, add one of the two built-in compatible Upgraders & Dialers. For example the `neffos/gorilla` sub-package helps us to adapt the gorilla websocket implementation into neffos.

Read more about [[Upgraders and Dialers|Upgraders-and-dialers]].

```go
import (
    "context"

    // [...]
    "github.com/kataras/neffos/gorilla"
)
```

Creating a websocket client is done by the `Dial` package-level function.

The `Dial` function accepts a `context.Context` as its first parameter which you can use to manage dialing timeout.

The final parameter you have to pass to create both client and server is a `ConnHandler` (`Events` or `Namespaces with Events`).

```go
client, err := neffos.Dial(context.Background(), gorilla.DefaultDialer, events)
```

## Connect the Client to a namespace

The client must be connected to one or more server namespaces (even if a namespace is empty `""`) in order to init the communication between them.

Let's connect our client to the `"v1"` namespace and send data to its `"echo"` event.

```go
c, err := client.Connect("v1")
c.Emit("echo", []byte("Greetings!"))
```

## Create the Server

A neffos server expects a compatible `neffos.Upgrader` to upgrade HTTP incoming connection to WebSocket.

```go
import (
    // [...]
    "github.com/kataras/neffos/gorilla"
)
```

Creating a websocket server is done by the `neffos.New` package-level function.

Define a `main` function and create the server with the events variable we declared above.

```go
func main() {
    websocketServer := neffos.New(gorilla.DefaultUpgrader, events)
}
```

## Run the Server

A websocket server should run inside an http endpoint, so clients can connect. We need to create an http web server and add a route which will serve and upgrade the incoming requests using the neffos server. For that, you can choose between standard package [net/http](https://golang.org/pkg/net/http/) and a high-performant package like [iris](https://github.com/kataras/iris).

The `neffos.Server` completes the `http.Handler` interface.

```go
func (*Server) ServeHTTP(http.ResponseWriter, *http.Request)
```

Assuming that we want our websocket clients to communicate with our websocket server through the `localhost:8080/echo` http endpoint;

If you choose `net/http`, this is how you register the neffos server to an http endpoint:

```go
import (
    // [...]
    "net/http"
)

func main() {
    // [websocketServer := neffos.New...]
    router := http.NewServeMux()
    router.Handle("/echo", websocketServer)

    http.ListenAndServe(":8080", router)
}
```

Otherwise install iris using the `go get -u github.com/kataras/iris` terminal command.
Iris has its own adapter for neffos, it lives inside its `iris/websocket` sub-package, we need to import that as well.

```go
import (
    // [...]
    "github.com/kataras/iris"
    "github.com/kataras/iris/websocket"
)

func main() {
    // [websocketServer := neffos.New...]
    app := iris.New()
    app.Get("/echo", websocket.Handler(websocketServer))

    app.Run(iris.Addr(":8080"))
}
```