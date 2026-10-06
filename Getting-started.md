Neffos gives you one API to work with. Server and client sides share the same keywords.

Here is a quick outline of the flow you'll use:

```mermaid
classDiagram
    direction LR

    class Conn {
        ID() string
        IsClient() bool
        Server() *Server
        Connect(ctx, namespace) *NSConn, error
        Namespace(namespace) *NSConn
        Send(Message) error
        Ask(ctx, Message) Message, error
        Set(key, value)
        Value~T~(key) T, bool
        Terminate(code, reason)
        Close()
        Err() error
    }

    class NSConn {
        Conn *Conn
        Send(event, body) error
        SendObject(event, v) error
        Ask(ctx, event, body) Message, error
        AskObject~Reply~(ctx, event, v) Reply, error
        JoinRoom(ctx, name) *Room, error
        Room(name) *Room
        Rooms() []*Room
        Broadcast(msgs...)
        Disconnect(ctx) error
    }

    class Room {
        NSConn *NSConn
        Name string
        Send(event, body) error
        SendObject(event, v) error
        Leave(ctx) error
    }

    class Message {
        Namespace string
        Room string
        Event string
        Body []byte
        Err error
        As~T~() T, error
        Unmarshal(ptr) error
    }

    Conn "1" --> "0..*" NSConn : Connect(namespace)
    NSConn "1" --> "0..*" Room : JoinRoom(name)
    NSConn ..> Message : Send fills Namespace
    Room ..> Message : Send fills Namespace and Room
```

The diagram is Mermaid, rendered by GitHub. For a PDF export or an editor without Mermaid, `_assets/api-outline.png` and `_assets/api-outline.svg` are rendered copies of `_assets/api-outline.mmd`.

All features are always in-sync between server and client side connections, each side gets notified of mutations.

End-developers can implement deadlines to actions like `Conn#Connect`, `Conn#Ask`, `NSConn#Disconnect`, `NSConn#Ask`, `NSConn#JoinRoom`, `Room#Leave` and etc.
Methods that have to do with remote side response accept a `context.Context` as their first argument.

### Dialing

1. Client connection is initialized through the `neffos.Dial` (or `neffos.dial` on javascript side) method.
2. Server can dismiss with an error any incoming client through its `server.OnConnect -> return err != nil` callback.


### Send data through events

1. `Emit` sends data and fires a specific event back to the remote side.
2. A client can NOT communicate directly to the rest of the clients.
3. Server is the only one which is able to send messages to one or more clients. 
4. To send data to every connection of a namespace, use `NSConn.Broadcast`. To send to every connection except the current one, use `NSConn.BroadcastOthers`. See [[Broadcast]].

---------

Now, let's start by building a small echo application between server and a client. Client will send something and server will respond with a prefix of `"echo back: "`.

Supposedly we have both server and client side in the same project (or package).

Create a new `main.go` file.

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

Callbacks are registered via the `Namespaces & Events` event-driven API. Let's add an `"echo"` event on a namespace called `"v1"`. Note that `Events` can be registered without a namespace as well but it's highly recommented that you put them under a non-empty namespace for future maintainability.


```go
events := make(neffos.Namespaces)
events.On("v1", "echo", onEcho)
```

**OR**

```go
var events = neffos.Namespaces{
    "v1": neffos.Events{
        "echo": onEcho,
    },
}
```

### Using a struct value

You can also register events based on a Go structure: `neffos.NewStruct(&yourType{})` returns a `*neffos.Struct[yourType]`, which is a `neffos.ConnHandler`. A struct with a `*neffos.NSConn` field gets a fresh instance per connection (built by a typed `SetInjector(func(*neffos.NSConn) *yourType)` if you set one); a struct without one just registers its methods as regular events. `NewStruct` also chains `SetNamespace`, `SetTimeouts`, `SetPingInterval`, `SetMaxMessageSize` and `SetEventMatcher`.

See [[Struct handlers|Struct-handlers]] for the full example.

## Create the Client

A neffos (Go) client expects a compatible `neffos.Dialer` to dial the neffos websocket server.

Among the neffos import statement, add one of the two built-in compatible Upgraders & Dialers. For example the `neffos/gorilla` sub-package helps us to adapt the gorilla websocket implementation into neffos.

Read more about [[Upgraders and Dialers|Upgraders-and-dialers]].

```go
import (
    // [...]
    "github.com/kataras/neffos/gorilla"
)
```

Creating a websocket client is done by the `Dial` package-level function.

The `Dial` function accepts a `context.Context` as its first parameter which you can use to manage dialing timeout.

The `url` as its third input parameter is the endpoint which our websocket server waits for incoming requests,  i.e `ws://localhost:8080/echo`.

The final parameter you have to pass to create both client and server is a `ConnHandler` (`Events` or `Namespaces with Events`).

```go
ctx := context.Background()
client, err := neffos.Dial(ctx, gorilla.DefaultDialer, "ws://localhost:8080/echo", events)
```

## Connect the Client to a Namespace

The client must be connected to one or more server namespaces (even if a namespace is empty `""`) in order to initialize the communication between them.

Let's connect our client to the `"v1"` namespace and emit the remote (in this case, server side's) `"echo"` event with the data of `"Greeetings!"`.

```go
c, err := client.Connect(ctx, "v1")
c.Emit("echo", []byte("Greetings!"))
```

The client's `onEcho` will be fired and it will print the message of `echo back: Greetings!`.

Note that event emitting and firing are asynchronous operations, if you exit the program immediately after it, there is not enough time to fire back the `"echo"` event that the server-side remotely fired from its side.

However, if you need to block until response is received use the `c.Ask` instead:

```go
responseMessage, err := c.Ask(ctx, "echo", []byte("Greetings!"))
```
In that case, the `responseMessage.Body` is expected to be `[]byte("echo back: Greetings!")`.

## Create the Server

Creating a websocket server is done by the `neffos.New` package-level function.

A neffos server expects a compatible `neffos.Upgrader` to upgrade HTTP incoming connection to WebSocket.

```go
websocketServer := neffos.New(gorilla.DefaultUpgrader, events)
```

## Run the Server

A websocket server should run inside an http endpoint, so clients can connect. We need to create an http web server and add a route which will serve and upgrade the incoming requests using the neffos server. For that, you can choose between standard package [net/http](https://golang.org/pkg/net/http/) and a high-performant package like [iris](https://github.com/kataras/iris).

The `neffos.Server` completes the `http.Handler` interface.

```go
func (*Server) ServeHTTP(http.ResponseWriter, *http.Request)
```

Assuming that we want our websocket clients to communicate with our websocket server through the `localhost:8080/echo` endpoint, follow the below guide.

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

**Access the `http.Request` from Conn**:

```go
func(c *neffos.NSConn, msg neffos.Message) error {
    req := c.Conn.Socket().Request()
}
```

Otherwise install iris using the `go get github.com/kataras/iris/v14@latest` terminal command.
Iris has its own adapter for neffos, it lives inside its `iris/v14/middleware/websocket` package, we need to import that as well.

```go
import (
    // [...]
    "github.com/kataras/iris/v14"
    "github.com/kataras/iris/v14/middleware/websocket"
)

func main() {
    // [websocketServer := neffos.New...]
    app := iris.New()

    // websocket.New turns the neffos server into an Iris handler. It must be
    // the last handler of the route, because it hijacks the connection.
    //
    // The connection ID comes from websocketServer.IDGenerator,
    // (http.ResponseWriter, *http.Request) string, unless you set an Iris one:
    //
    // websocket.Options{IDGenerator: func(ctx iris.Context) string {
    //     return ctx.Header("X-Username")
    // }}
    app.Get("/echo", websocket.New(websocketServer, websocket.Options{}))

    app.Listen(":8080")
}
```

**Access the `iris.Context` from Conn**:

```go
import "github.com/kataras/iris/v14/middleware/websocket"

var _ = func(c *neffos.NSConn, msg neffos.Message) error {
    ctx := websocket.GetContext(c.Conn) // a read-only copy of the handshake request's context
    _ = ctx
    return nil
}
```

## Putting it all together

The final program, which contains both server and client side, fits in one small `main.go` file. The runnable version lives at `_examples/01-getting-started/01-echo`.

```go
package main

import (
    "context"
    "log"
    "net/http"
    "os"

    "github.com/kataras/neffos"
    "github.com/kataras/neffos/gorilla"
)

var events = neffos.Namespaces{
    "v1": neffos.Events{
        "echo": onEcho,
    },
}

func onEcho(c *neffos.NSConn, msg neffos.Message) error {
    body := string(msg.Body)
    log.Println(body)

    if !c.Conn.IsClient() {
        newBody := append([]byte("echo back: "), msg.Body...)
        return neffos.Reply(newBody)
    }

    return nil
}

func main() {
    args := os.Args[1:]
    if len(args) == 0 {
        log.Fatalf("expected program to start with 'server' or 'client' argument")
    }
    side := args[0]

    switch side {
    case "server":
        runServer()
    case "client":
        runClient()
    default:
        log.Fatalf("unexpected argument, expected 'server' or 'client' but got '%s'", side)
    }
}

func runServer() {
    websocketServer := neffos.New(gorilla.DefaultUpgrader, events)

    router := http.NewServeMux()
    router.Handle("/echo", websocketServer)

    log.Println("Serving websockets on localhost:8080/echo")
    log.Fatal(http.ListenAndServe(":8080", router))
}

func runClient() {
    ctx := context.Background()
    client, err := neffos.Dial(ctx, gorilla.DefaultDialer, "ws://localhost:8080/echo", events)
    if err != nil {
        panic(err)
    }

    c, err := client.Connect(ctx, "v1")
    if err != nil {
        panic(err)
    }

    c.Emit("echo", []byte("Greetings!"))

    // a channel that blocks until client is terminated,
    // i.e by CTRL/CMD +C.
    <-client.NotifyClose
}
```

**Run it**

```sh
$ go run main.go server
> 2019/06/29 02:24:41 Serving websockets on localhost:8080/echo
> 2019/06/29 02:25:34 Greetings!
```

```sh
$ go run main.go client
> 2019/06/29 02:25:34 echo back: Greetings!
```

The JavaScript [library](https://github.com/kataras/neffos.js) is aligned with the Go client's methods.

**1.** Import the `neffos.js` library as an ES module (bundlers and TypeScript):

```js
import * as neffos from "neffos.js";
```

Node.js CJS code uses `require` instead:

```js
const neffos = require("neffos.js");
```

In a browser with no bundler, load the global build from a script tag:

```html
<script src="https://cdn.jsdelivr.net/npm/neffos.js@0.3/dist/neffos.global.min.js"></script>
```

**2.** For example, to register events and dial:

```js
const events = {
    echo: function (nsConn, msg) {
        window.alert(msg.Body);
    },
};

const conn = await neffos.dial("ws://localhost:8080/echo", { v1: events });
```

**3.** Connect to the `"v1"` namespace, emit and wait for a reply with `ask`:

```js
try {
    const nsConn = await conn.connect("v1");
    nsConn.emit("echo", "Greetings!");

    const reply = await nsConn.ask("echo", "Greetings!");
    console.log(reply.Body); // "echo back: Greetings!"
} catch (err) {
    console.log(err);
}
```

See [[Examples]] for the full set of runnable Go and JavaScript example apps.
