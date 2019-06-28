Neffos provides a comprehensive API to work with. Identical API and keywords between server and client sides.

Let's start by building a small "chat" application between server and a client.

Supposedly we have both server and client side in the same project (or package).

Create a new `my_chat.go` file.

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

```go
func onChat(nsConn *neffos.NSConn, msg neffos.Message) error {
    body := string(msg.Body)
    log.Println(body)
}
```

Callbacks are registered via the `Namespaces & Events` event-driven API. Let's add a `"chat"` event on a namespace called `"v1"`. Note that `Events` can be registered without a namespace but it's highly recommented that you put them under a non-empty namespace for future maintainability.

```go
var events = neffos.Namespaces{
    "v1": neffos.Events{
        "chat": onChat,
    },
}
```

## Create the server

Creating a websocket server is done by the `neffos.New` package-level function.

A neffos server expects a compatible `neffos.Upgrader` to upgrade HTTP incoming connection to WebSocket. A neffos (Go) client expects a compatible `neffos.Dialer` to dial the neffos websocket server.

Among the neffos import statement, add one of the two built-in compatible Upgraders & Dialers. For example the `neffos/gorilla` sub-package helps us adapt the gorilla websocket implementation into neffos.

Read more about [[Upgraders and Dialers|Upgraders-and-dialers]].

```go
import (
    // [...]
    "github.com/kataras/neffos/gorilla"
)
```

Define a `main` function and create the server with the events variable we declared above.

```go
func main() {
    websocketServer := neffos.New(gorilla.DefaultUpgrader, events)
}
```

A websocket server should run inside an http endpoint, so clients can connect. We need to create an http web server and add a route which will serve and upgrade the incoming requests using the neffos server. For that, you can choose between standard package [net/http](https://golang.org/pkg/net/http/) and a high-performant package like [iris](https://github.com/kataras/iris).

The `neffos.Server` completes the `http.Handler` interface.

```go
func (*Server) ServeHTTP(http.ResponseWriter, *http.Request)
```

Assuming that we want our websocket clients to communicate with our websocket server through the `localhost:8080/chat` http endpoint;

If you choose `net/http`, this is how you register the neffos server to an http endpoint:

```go
import (
    // [...]
    "net/http"
)

func main() {
    // [websocketServer = ...]
    router := http.NewServeMux()
    router.Handle("/chat", websocketServer)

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
    // [websocketServer = ...]
    app := iris.New()
    app.Get("/chat", websocket.Handler(websocketServer))

    app.Run(iris.Addr(":8080"))
}
```