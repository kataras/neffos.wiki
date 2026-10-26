As we've seen on a part of the [[Getting Started|Getting-started]] section the client (or server) can also block/wait and catch a response from the remote side anywhere in the application flow, you are not limited to the asynchronous event-driven API. Both methods and styles are used in a typical, common, application.

## The Conn Ask

Use this method when you have access to the connection value that you want to ask for.

The `Conn.Ask` and `NSConn.Ask` methods do exactly that.

In this section you will learn how to create a question-answer flow and how to manage incoming remote event errors, remember? Event callback can return an `error` too.

In this example, for simplicity, the client asks and the server replies, but this can be converted to a bidirectional flow too. Each `NSConn` and `Conn` method can be used by both server and client sides.

The application is fairly simple, the client will provide a date `month-day-year` and server will reply back if its a work day or if the date is not valid for work, it's a day off or the provided time format is invalid.

Calling `Ask` from inside an event callback is safe: the reader goroutine that would otherwise be blocked running that callback dispatches any unrelated incoming frame to its own event while it waits for the `Ask` reply, on the same goroutine. So a handler that calls `Ask` can end up running another handler re-entrantly before its own `Ask` call returns. See [[What's new in v0.0.25|Migrating-to-v0.0.25]] for the behaviour-change note and `Conn.Ask`'s doc comment for the precise condition.

## Create & run the Server

The server side first: one namespace, one event that answers.

```go
const namespace = "default"

var errDayOff = errors.New("day off")

func runServer() {
    websocketServer := neffos.New(
        gorilla.DefaultUpgrader,
        neffos.Namespaces{
            namespace: neffos.Events{
                "workday": func(c *neffos.NSConn, msg neffos.Message) error {
                    date := string(msg.Body)
                    t, err := time.Parse("01-02-2006", date)
                    if err != nil {
                        return err
                    }

                    weekday := t.Weekday()

                    if weekday == time.Saturday || weekday == time.Sunday {
                        return errDayOff
                    }

                    responseText := fmt.Sprintf("it's %s, do your job.", weekday)
                    return neffos.Reply([]byte(responseText))
                },
            },
        })

    router := http.NewServeMux()
    router.Handle("/", websocketServer)

    log.Println("Serving websockets on localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", router))
}
```

## Create & run the Client

Continue with our client-side.

```go
func runClient() {
    // Make the client error-aware of the `errDayoff`
    // If that's missing the `Message.Err.Error() string` would still match it
    // but comparison of err == errDayOff wouldn't be a valid one.
    neffos.RegisterKnownError(errDayOff)

    dialCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    client, err := neffos.Dial(dialCtx,
        gorilla.DefaultDialer,
        "ws://localhost:8080",
        // Empty events because client does not need an event callback in this case.
        // The client is only uses the `Ask` method which allows the caller
        // to manage the response manually even if a local event is not registered at all.
        neffos.Namespaces{namespace: neffos.Events{}},
    )
    if err != nil {
        panic(err)
    }

    c, err := client.Connect(dialCtx, namespace)
    if err != nil {
        panic(err)
    }

    fmt.Println("Please specify a date of format: mm-dd-yyyy")

    for {
        fmt.Print(">> ")
        var date string
        fmt.Scanln(&date)

        // A fresh deadline per Ask: Ask with a context that never fires would
        // pin this goroutine forever if the server went silent.
        ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        response, err := c.Ask(ctx, "workday", []byte(date))
        cancel()
        if err != nil {
            if err == errDayOff {
                // >> 06-29-2019
                // it's a day off!
                fmt.Println("it's a day off!")
            } else {
                // >> 13-29-2019
                // error received: parsing time "13-29-2019": month out of range
                fmt.Printf("error received: %v\n", err)
            }

            continue
        }

        // >> 06-24-2019
        // it's Monday, do your job.
        fmt.Println(string(response.Body))
    }
}
```

Note that the error managment works the same way with the event-driven API too. Instead of `response, [err] := c.Ask(...)` the `err` error is stored at the incoming `Message.Err` field, a quick view:

```go
func onSomething(c *neffos.NSConn, msg neffos.Message) error {
    if msg.Err != nil {
        if msg.Err == errDayOff {
            // [handle errDayoff...]
        }
    }
    return nil
}
```

Read more at [[Errors]] section.

## The Server Ask

Use this method when you:

* do NOT have access to the connection value that you want to ask for or
* want to wait for a reply from a client that may be served by another neffos server (when your app is [[scaled out|Scale-out]]).

The `Server.Ask` method is like `Server.Broadcast` but it blocks until response,
from a specific connection (when `"msg.To"` is filled) or
from the first connection which will reply to this `"msg"`.

1. Accepts a context for deadline as its first input argument.
2. The second argument is the request message which should be sent to a specific namespace:event like the `Conn/NSConn.Ask`.

```go
func (s *Server) Ask(ctx context.Context, msg Message) (Message, error)
```

Example Client Event:

```go
events := neffos.Events{
    "onAsk": func(c *neffos.NSConn, msg neffos.Message) error {
        return neffos.Reply([]byte("I am fine"))
    },
}
```

**Usage**

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

response, err := websocketServer.Ask(ctx, neffos.Message{
    // To:     toConnID,
    Namespace: namespace,
    Event:     "onAsk",
    Body:      []byte("how are you?"),
})
if err != nil {
    // [handle err...]
}
```

response.Body would be `[]byte("I am fine")`.

## Typed round trips: `AskObject` and `ReplyObject`

When both sides exchange structs rather than raw bytes, `NSConn.AskObject[Reply]` encodes the request with `neffos.Marshal`, waits, and decodes the reply body into a `Reply`; `neffos.ReplyObject` is `Reply` for a value. An encoding failure on either side is an `error`, never a half-written body.

```go
func (ns *NSConn) AskObject[Reply any](ctx context.Context, event string, v any) (Reply, error)
func ReplyObject(v any) error
```

```go
// server
"profile": func(c *neffos.NSConn, msg neffos.Message) error {
    req, err := msg.As[ProfileRequest]()
    if err != nil {
        return err
    }
    return neffos.ReplyObject(profiles.Load(req.ID))
},

// client
profile, err := c.AskObject[Profile](ctx, "profile", ProfileRequest{ID: 42})
```

`Server.Ask` has no typed form, because its reply comes from one of many connections and a `Message` is the honest shape there; call `response.As[T]()` on what it returns. See [[Encoding]] for the encoder and its options.

## From JavaScript

`NSConn.ask(event, body, options?)` mirrors the Go client's `NSConn.Ask`: it sends the event and resolves with the reply `Message`, or rejects on error or timeout.

```js
const reply = await nsConn.ask("workday", "06-24-2019");
console.log(reply.Body); // "it's Monday, do your job."
```

Rejection semantics: an error reply (`Message.Err` set on the Go side) rejects the promise with that error, resolved to the shared sentinel if it's a known one (see [[Errors]]). A connection that closes while an `ask` is pending rejects it with `ErrClosed`; that is the specific sentinel a dropped connection produces, not something `neffos.isCloseError` recognizes on its own (it only matches a `CloseError` or the literal `"[-1] write closed"` text). Check for both:

```js
try {
    const reply = await nsConn.ask("workday", "13-29-2019");
} catch (err) {
    if (err === neffos.ErrClosed || neffos.isCloseError(err)) {
        // the connection closed while waiting
    } else {
        // a domain error, e.g. errDayOff
        console.log(err.message);
    }
}
```

`AskOptions` lets you bound an individual `ask` call independently of the connection's own timeouts:

```js
const reply = await nsConn.ask("workday", "06-24-2019", {
    timeout: 5000,
    signal: controller.signal,
});
```

See the runnable example at `_examples/01-getting-started/06-ask-and-errors`.
