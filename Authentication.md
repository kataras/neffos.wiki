You can check for authentication and force-close a client at any state of your application, on `Server.OnConnect` or through event callbacks for example. The recommended way is to do that on the HTTP handshake, before upgrade to the websocket subprotocol, but it really depends on your app's flow and requirements.

Let's see three small examples here, two with `net/http` and one more real-world example using JWT authentication and [Iris](https://github.com/kataras/iris).

The first one is simple enough, it does the authentication before the websocket server's handler execution, through a middleware using the std `net/http` library.

Let's assume that the `isAuthenticated(r *http.Request) bool` function is our method to check if a client request is authenticated or not.

```go
// [websocketServer := neffos.New...]

router := http.NewServeMux()
router.HandleFunc("/websocket_endpoint", func(w http.ResponseWriter, r *http.Request){
    if !isAuthenticated(r) {
        statusCode := http.StatusUnauthorized // 401.
        http.Error(w, http.StatusText(statusCode), statusCode)
        return
    }

    // if succeed continue to our websocket app.
    websocketServer.ServeHTTP(w,r)
})

http.ListenAndServe(":8080", router)
```

The second one is simple too, we just move the authentication process to the `Server.OnConnect` instead. You can get the original `http.Request` by `Conn.Socket().Request()`.

Remember, if a `Server.OnConnect` event returns a non-nil error then the server immediately closes the connection before everything else. The client-side will receive this error through its `client, err := neffos.Dial(...)` for Go client and `catch` callback of the javascript's `neffos.dial(...)` function(see below).

```go
// [websocketServer := neffos.New...]
websocketServer.OnConnect = func(c *neffos.Conn) error {
    r := c.Socket().Request()
    if !isAuthenticated(r) {
        // this error will return back to
        // the client's `neffos.Dial` function.
        return errors.New("not authenticated")
    }

    // if succeed...
    log.Printf("[%s] connected to the server", c.ID())
    return nil
}
```

```go
// [client, err := neffos.Dial...]
if err != nil {
    // err.Error() == "not authenticated"
    // [handle unauthenticated error...]
}
```

Finally, let's continue with a more real-world example using JWT and Iris. Iris v14 ships its own jwt middleware under `iris/v14/middleware/jwt` and its neffos adapter under `iris/v14/middleware/websocket`, no separate module to install.

**1.** If you don't have Iris installed yet:

```sh
$ go get github.com/kataras/iris/v14@latest
```

**2.** A `*jwt.Verifier` reads the token from the `Authorization: Bearer` header. `WithQueryToken` also accepts a `?token=` url parameter, which a browser needs because its `WebSocket` cannot set handshake headers. The `Verify` method builds the middleware.

```go
import (
    // [...]
    "github.com/kataras/iris/v14/middleware/jwt"
)

// [...]

verifier := jwt.NewVerifier(jwt.HS256, []byte("My Secret")).WithQueryToken()

type userClaims struct {
    Username string `json:"username"`
}

verifyMiddleware := verifier.Verify(func() any { return new(userClaims) })
```

**3.** To register it before the websocket upgrade, prepend the `verifyMiddleware` to the registered websocket endpoint route, before `websocket.New(websocketServer, websocket.Options{})`, which must be the last handler because it hijacks the connection. A rejected token stops the chain, so no websocket is opened for it.

```go
import (
    "github.com/kataras/iris/v14"
    "github.com/kataras/iris/v14/middleware/jwt"
    "github.com/kataras/iris/v14/middleware/websocket"
    "github.com/kataras/neffos"
)

func main() {
    app := iris.New()
    // [websocketServer := neffos.New....]
    app.Get("/echo", verifyMiddleware, websocket.New(websocketServer, websocket.Options{
        // Optional: the verified username becomes the connection ID.
        IDGenerator: func(ctx iris.Context) string {
            claims, _ := jwt.Get[*userClaims](ctx)
            return claims.Username
        },
    }))
    app.Listen(":8080")
}
```

**3.1.** To check the token on an event instead, call `verifier.VerifyToken` by hand and return any error from the event callback.

```go
// [websocketServer := neffos.New....]
websocketServer.OnConnect = func(c *neffos.Conn) error {
    token := verifier.RequestToken(websocket.GetContext(c))
    if token == "" {
        return errors.New("missing token")
    }

    if _, err := verifier.VerifyToken([]byte(token)); err != nil {
        // this error reaches the client's `neffos.Dial` and refuses the connection.
        return err
    }

    log.Printf("[%s] connected to the server", c.ID())
    return nil
}
```

**4.** To get the claims inside a websocket event callback, use `jwt.Get` on `websocket.GetContext(conn)`, a read-only copy of the handshake request's context that keeps the value the `Verify` middleware stored:

```go
func(nsConn *neffos.NSConn, msg neffos.Message) error {
    ctx := websocket.GetContext(nsConn.Conn)
    user, _ := jwt.Get[*userClaims](ctx)

    log.Printf("This is an authenticated request for %s\n", user.Username)
    // [...]
    return nil
}
```

**5.** And the client side, in this case a browser, might look something like this. A browser's `WebSocket` cannot set custom headers, so the token travels as a `?token=` query parameter, which `WithQueryToken` above accepts.

```js
const token = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIx" +
"MjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0Ijoz" +
"MjEzMjF9.8waEX7-vPKACa-Soi1pQvW3Rl8QY-SUFcHKTLZI4mvU";

const wsURL = "ws://localhost:8080/echo?token=" + token;
// [...]
try {
    const conn = await neffos.dial(wsURL, { namespace: events });
} catch (err) {
    // [handle unauthenticated error...]
}
```

On Node.js with the `ws` package passed as `Options.WebSocket`, you can send the token as a real `Authorization` header instead, since `ws` supports a headers option that a browser `WebSocket` does not:

```js
import WebSocket from "ws";

const conn = await neffos.dial(wsURL, { namespace: events }, {
    WebSocket,
    headers: { Authorization: "Bearer " + token },
});
```

> Of course, in production your server side must have routes whose job is to create the tokens for each of your users, and the client side must store the token and send it on every request.

## Closing with a status code

An `OnConnect`, or any event callback, can also reject or end a connection with a specific close code and reason by returning a `neffos.CloseError`, for example `neffos.CloseError{Code: neffos.ClosePolicyViolation, Reason: "token expired"}`. See [[Close codes and shutdown|Close-codes-and-shutdown]].

See the runnable examples at `_examples/01-getting-started/07-authentication` and `_examples/09-integrations/iris-jwt`.
