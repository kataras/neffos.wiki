With neffos you can send any type of data, remember? The `neffos.Message.Body` field is just a `[]byte`. At short, the `neffos.Message.Body` is the raw data client/server sends, users of the neffos package can use any format to unmarshal on read and marshal to send, such as `protocol-buffers`, `encoding/json`, `encoding/xml` and etc.

In this section you will learn how to send a Go value as a `JSON` body per [[Rooms]] with `SendObject`, and how to read it back inside an event callback with `Message.As`. The default encoder is the standard library's `encoding/json/v2`.

## The typed helpers

```go
func (ns *NSConn) SendObject(event string, v any) error
func (r *Room) SendObject(event string, v any) error
func (ns *NSConn) AskObject[Reply any](ctx context.Context, event string, v any) (Reply, error)
func ReplyObject(v any) error

func (m Message) As[T any]() (T, error)
func (m *Message) Unmarshal(outPtr any) error

func Marshal(v any) ([]byte, error)
```

`SendObject` is `Send` for a value: it encodes `v` and sends the result as the body, or returns the encoding error and sends nothing. `AskObject` and `ReplyObject` do the same for the request/response pattern, see [[The ask method|The-ask-method]]. On the receiving side `msg.As[T]()` decodes the body into a new `T`; `msg.Unmarshal(&v)` is the same thing for a value you already have. `Marshal` is the function all of them call; use it when you build a `neffos.Message` by hand, for example for `Server.Broadcast`. It used to return only `[]byte` and hide a failure in the body text; since v0.0.25 it returns the error.

```go
"chat": func(c *neffos.NSConn, msg neffos.Message) error {
    m, err := msg.As[userMessage]()
    if err != nil {
        return err
    }
    return c.Room(msg.Room).SendObject("chat", m)
},
```

## The encoder: `encoding/json/v2`

```go
package neffos

type (
    Marshaler   func(v any) ([]byte, error)
    Unmarshaler func(body []byte, outPtr any) error
)

var (
    DefaultMarshaler   Marshaler   // encoding/json/v2 Marshal with JSONMarshalOptions
    DefaultUnmarshaler Unmarshaler // encoding/json/v2 Unmarshal with JSONUnmarshalOptions

    JSONMarshalOptions   json.Options
    JSONUnmarshalOptions json.Options
)

type (
    MessageObjectMarshaler interface {
        Marshal() ([]byte, error)
    }

    MessageObjectUnmarshaler interface {
        Unmarshal(body []byte) error
    }
)
```

A value that implements `MessageObjectMarshaler` encodes itself, and a pointer that implements `MessageObjectUnmarshaler` decodes itself; that is how a protobuf or a hand-rolled format plugs in without touching the defaults (see [[Protobufs]]). Everything else goes through `DefaultMarshaler` and `DefaultUnmarshaler`.

The defaults are `encoding/json/v2` with options that keep what a deployed client depends on from the old `encoding/json`: map keys are sorted, so a body is byte-stable; invalid UTF-8 in a string is replaced with U+FFFD on encode instead of failing the message; `time.Duration` is an int64 nanosecond count; member names match case-insensitively on decode (with `_` and `-` kept significant, as v1 did). The rest is v2 behaviour, and it is worth a look at your own structs:

| Before (`encoding/json`) | Now (`encoding/json/v2`) |
|---|---|
| a nil slice encodes as `null` | encodes as `[]`; a nil map as `{}` |
| `omitempty` drops `0`, `false`, `""` and zero structs | `omitempty` drops empty JSON values only (`""`, `[]`, `{}`, `null`); use `omitzero` to drop Go zero values |
| `<`, `>`, `&` are HTML-escaped | sent as is |
| a duplicated object key keeps the last value | the body is rejected with an error |
| invalid UTF-8 in an incoming string is replaced | the body is rejected with an error |
| `[N]byte` encodes as an array of numbers | encodes as base64 |

To bring one of them back, extend the options; they are read on every call, so this can be done once at startup:

```go
import json "encoding/json/v2"

neffos.JSONMarshalOptions = json.JoinOptions(neffos.JSONMarshalOptions, json.FormatNilSliceAsNull(true))
```

For another format altogether, assign your own `Marshaler`/`Unmarshaler`:

```go
neffos.DefaultMarshaler = func(v any) ([]byte, error) { return msgpack.Marshal(v) }
neffos.DefaultUnmarshaler = func(b []byte, out any) error { return msgpack.Unmarshal(b, out) }
```

Both are package variables, so set them before the first message and from one place.

## Create our userMessage structure

```go
// file: main.go

// userMessage implements `neffos.MessageObjectMarshaler` and `neffos.MessageObjectUnmarshaler`.
type userMessage struct {
    From string `json:"from"`
    Text string `json:"text"`
}

// Defaults to `DefaultMarshaler` and `DefaultUnmarshaler` (encoding/json/v2)
// if the type has no Marshal and Unmarshal methods. For the example's sake we implement
// MessageObjectMarshaler and MessageObjectUnmarshaler too, since these let you customize the wire format.
// The import is `json "encoding/json/v2"`.
func (u *userMessage) Marshal() ([]byte, error) {
    return json.Marshal(u)
}

func (u *userMessage) Unmarshal(b []byte) error {
    return json.Unmarshal(b, u)
}
```

## Define the server and client events

```go
// file: main.go

var serverAndClientEvents = neffos.Namespaces{
    namespace: neffos.Events{
        neffos.OnNamespaceConnected: func(c *neffos.NSConn, msg neffos.Message) error {
            log.Printf("[%s] connected to namespace [%s].", c, msg.Namespace)
            return nil
        },
        neffos.OnNamespaceDisconnect: func(c *neffos.NSConn, msg neffos.Message) error {
            log.Printf("[%s] disconnected from namespace [%s].", c, msg.Namespace)
            return nil
        },

        neffos.OnRoomJoined: func(c *neffos.NSConn, msg neffos.Message) error {
            text := fmt.Sprintf("[%s] joined to room [%s].", c, msg.Room)
            log.Printf("\n%s", text)

            // notify others.
            if !c.Conn.IsClient() {
                c.BroadcastOthers(neffos.Message{
                    Namespace: msg.Namespace,
                    Room:      msg.Room,
                    Event:     "notify",
                    Body:      []byte(text),
                })
            }

            return nil
        },
        neffos.OnRoomLeft: func(c *neffos.NSConn, msg neffos.Message) error {
            text := fmt.Sprintf("[%s] left from room [%s].", c, msg.Room)
            log.Printf("\n%s", text)

            // notify others.
            if !c.Conn.IsClient() {
                c.BroadcastOthers(neffos.Message{
                    Namespace: msg.Namespace,
                    Room:      msg.Room,
                    Event:     "notify",
                    Body:      []byte(text),
                })
            }

            return nil
        },

        "chat": func(c *neffos.NSConn, msg neffos.Message) error {
            if !c.Conn.IsClient() {
                c.BroadcastOthers(msg)
            } else {
                userMsg, err := msg.As[userMessage]()
                if err != nil {
                    return err
                }
                fmt.Printf("%s >> [%s] says: %s\n", msg.Room, userMsg.From, userMsg.Text)
            }
            return nil
        },
        // client-side only event to catch any server messages comes from the custom "notify" event.
        "notify": func(c *neffos.NSConn, msg neffos.Message) error {
            if !c.Conn.IsClient() {
                return nil
            }

            fmt.Println(string(msg.Body))
            return nil
        },
    },
}
```

## Create and run our Server

```go
// file: main.go

func startServer() {
    server := neffos.New(gobwas.DefaultUpgrader, serverAndClientEvents)
    server.IDGenerator = func(w http.ResponseWriter, r *http.Request) string {
        if userID := r.Header.Get("X-Username"); userID != "" {
            return userID
        }

        return neffos.DefaultIDGenerator(w, r)
    }

    server.OnUpgradeError = func(err error) {
        log.Printf("ERROR: %v", err)
    }

    server.OnConnect = func(c *neffos.Conn) error {
        if c.WasReconnected() {
            log.Printf("[%s] connection is a result of a client-side re-connection, with tries: %d", c.ID(), c.ReconnectTries)
        }

        log.Printf("[%s] connected to the server.", c)

        // if returns non-nil error then it refuses the client to connect to the server.
        return nil
    }

    server.OnDisconnect = func(c *neffos.Conn) {
        log.Printf("[%s] disconnected from the server.", c)
    }

    log.Printf("Listening on: %s\nPress CTRL/CMD+C to interrupt.", addr)
    http.Handle("/", http.FileServer(http.Dir("./browser")))
    http.Handle(endpoint, server)
    log.Fatal(http.ListenAndServe(addr, nil))
}
```

## Create our (Go) Client side

```go
// file: main.go

func startClient() {
    scanner := bufio.NewScanner(os.Stdin)

    fmt.Print("Please specify a username: ")
    if !scanner.Scan() {
        return
    }
    username := scanner.Text()

    // init the websocket connection by dialing the server.
    client, err := neffos.Dial(
        // Optional context cancelation and deadline for dialing.
        context.Background(),
        // The underline dialer, can be also a gobwas.Dialer/DefautlDialer or a gorilla.Dialer/DefaultDialer.
        // Here we wrap a custom gobwas dialer in order to send the username among, on the handshake state,
        // see `startServer().server.IDGenerator`.
        gobwas.Dialer(gobwas.Options{Header: gobwas.Header{"X-Username": []string{username}}}),
        // The endpoint, i.e ws://localhost:8080/path.
        addr+endpoint,
        // The namespaces and events, can be optionally shared with the server's.
        serverAndClientEvents)

    if err != nil {
        log.Fatal(err)
    }

    defer client.Close()

    go func() {
        <-client.NotifyClose
        os.Exit(0)
    }()

    // connect to the "default" namespace.
    c, err := client.Connect(context.Background(), namespace)
    if err != nil {
        log.Fatal(err)
    }
    askRoom:
    fmt.Print("Please specify a room to join, i.e room1: ")
    if !scanner.Scan() {
        log.Fatal(scanner.Err())
    }
    roomToJoin := scanner.Text()

    room, err := c.JoinRoom(context.Background(), roomToJoin)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Fprint(os.Stdout, ">> ")

    for {
        if !scanner.Scan() {
            log.Printf("ERROR: %v", scanner.Err())
            break
        }

        text := scanner.Text()

        if text == "exit" {
            break
        }

        if text == "leave" {
            room.Leave(context.Background())
            goto askRoom
        }

        // username is the connection's ID ==
        // room.String() returns -> NSConn.String() returns -> Conn.String() returns -> Conn.ID()
        // which generated by server-side via `Server#IDGenerator`.
        userMsg := userMessage{From: username, Text: text}
        if err := room.SendObject("chat", userMsg); err != nil {
            log.Printf("ERROR: %v", err)
        }

        fmt.Fprint(os.Stdout, ">> ")
    }
}
```

## Create our (JavaScript) browser client side

In this example, we make an exception and we include the browser side as well, so you can have a small taste of it. The browser loads the global build from a script tag:

```html
<script src="https://cdn.jsdelivr.net/npm/neffos.js@0.3/dist/neffos.global.min.js"></script>
```

Read more about [neffos.js](https://github.com/kataras/neffos.js).

```js
// file: browser/app.js

var scheme = document.location.protocol == "https:" ? "wss" : "ws";
var port = document.location.port ? ":" + document.location.port : "";
var wsURL = scheme + "://" + document.location.hostname + port + "/echo";

var outputTxt = document.getElementById("output");

function addMessage(msg) {
    outputTxt.innerHTML += msg + "\n";
}

function handleError(reason) {
    console.log(reason);
    window.alert(reason);
}

class UserMessage {
    constructor(from, text) {
        this.from = from;
        this.text = text;
    }
}


async function handleNamespaceConnectedConn(nsConn) {
    const roomToJoin = prompt("Please specify a room to join, i.e room1: ");
    nsConn.joinRoom(roomToJoin);

    let inputTxt = document.getElementById("input");
    let sendBtn = document.getElementById("sendBtn");

    sendBtn.disabled = false;
    sendBtn.onclick = function () {
        const input = inputTxt.value;
        inputTxt.value = "";

        switch (input) {
            case "leave":
                nsConn.room(roomToJoin)?.leave();
                break;
            default:
                const userMsg = new UserMessage(nsConn.conn.ID, input);
                nsConn.emit("chat", neffos.marshal(userMsg));
                addMessage("Me: " + input);
        }
    };
}

async function runExample() {
    // You can omit the "default" and simply define only Events, the namespace will be an empty string"",
    // however if you decide to make any changes on this example make sure the changes are reflecting inside the ../server.go file as well.
    try {
        const username = prompt("Please specify a username: ");

        const conn = await neffos.dial(wsURL, {
            default: { // "default" namespace.
                _OnNamespaceConnected: function (nsConn, msg) {
                    addMessage("connected to namespace: " + msg.Namespace);
                    handleNamespaceConnectedConn(nsConn);
                },
                _OnNamespaceDisconnect: function (nsConn, msg) {
                    addMessage("disconnected from namespace: " + msg.Namespace);
                },
                _OnRoomJoined: function (nsConn, msg) {
                    addMessage("joined to room: " + msg.Room);
                },
                _OnRoomLeft: function (nsConn, msg) {
                    addMessage("left from room: " + msg.Room);
                },
                notify: function (nsConn, msg) {
                    addMessage(msg.Body);
                },
                chat: function (nsConn, msg) { // "chat" event.
                    const userMsg = msg.unmarshal()
                    addMessage(userMsg.from + ": " + userMsg.text);
                }
            }
        }, {
            headers: {
                'X-Username': username
            },
            // In neffos.js 0.3.0, a number here sets the first retry delay in
            // milliseconds; the client backs off exponentially after that
            // (defaults: factor 2, capped at 30s). See [[Reconnection]].
            reconnect: 5000
        });

        conn.connect("default");

    } catch (err) {
        handleError(err);
    }
}

runExample();
```

## How to run

The browser build is already a static file, so there is no build step. Open a terminal window and execute:

```sh
$ go run main.go server
```

Then open a web browser window and navigate to <http://localhost:8080>. Each window will ask for a username and a room to join. Each window (client connection) and the server get notified of namespace connected/disconnected, room joined/left and chat events.

To start the Go client side, open a new terminal window and execute:

```sh
$ go run main.go client
```

It will ask you for a username and a room to join as well. It acts exactly the same as the `./browser/app.js` browser-side application.

Read the full source code of this example at `_examples/01-getting-started/05-encoding`, and the browser build at `_examples/01-getting-started/12-browser-client`.

## Binary bodies

The examples above send JSON text. For raw bytes, protobuf-encoded messages or other binary payloads, see [[Binary messages|Binary-messages]].

You can continue by learning how to send and receive [[Protobufs]].
