## When to use this page

- You want a remote error returned from an event callback to compare equal to your local error variable.
- You need to gracefully handle "the other side closed the connection" vs "the other side returned a domain error".
- You want a dynamic error type whose text changes at runtime to still match across the wire.

## How neffos separates errors from bodies

When an event callback returns a non-nil `error`, neffos transmits the error's text as the `Message.Err` field on the other side (instead of `Message.Body`). On the receiving side you get back a plain `errors.New(text)` by default, comparable by text only.

To get sentinel-style equality (`err == MyError` or `errors.Is(err, MyError)`), register the error as "known" on both sides via `neffos.RegisterKnownError`.

## Standard known errors

These errors are pre-registered. You can compare incoming `Message.Err` against them directly:

| Error | Meaning |
|-------|---------|
| `neffos.ErrBadNamespace` | The other side does not declare the namespace you tried to connect to / send to. |
| `neffos.ErrBadRoom` | Attempted to leave a room that was never joined. |
| `neffos.ErrWrite` | The underlying connection is closed (write failed). |
| `neffos.ErrInvalidPayload` | Received a message that does not match the neffos wire format. |

`neffos.ErrMessageTooBig` is not in this pre-registered list (it never travels as a `Message.Err`, so there is nothing to register): it is the local error the receiving side's own `Conn.Err()` reports after it, not the sender, enforces `WithTimeout.MaxMessageSize`. See [[Binary messages|Binary-messages]] for which side sees which error and close code.

Helpers for higher-level error categorization:

| Function | Returns true when |
|----------|-------------------|
| `neffos.IsCloseError(err)` | The remote side closed the connection (normal or forced). |
| `neffos.IsDisconnectError(err)` | The error is a close OR a timeout. |
| `neffos.IsTimeoutError(err)` | The error came from a read/write deadline. |
| `neffos.IsTryingToReconnect(err)` | Returned by `Upgrade` when a client is mid-reconnection (not a real failure). |

`neffos.CloseError{Code: 1008, Reason: "not allowed"}` is a constructible value you can **return from an event callback** to force-close the remote connection with a specific WebSocket close code and a human-readable reason. `neffos.CloseStatus(err)` reads the code back out of any error (it returns -1 when `err` is not a `CloseError`, directly or wrapped). See [[Close codes and shutdown|Close-codes-and-shutdown]] for the full list of codes and how `Conn.Err()`/`CloseStatus` fit together.

## Registering a custom known error

Define the error once in a shared package and register it before any `New`/`Dial`:

```go
// myapp/shared/errors.go
package shared

import (
    "errors"
    "github.com/kataras/neffos"
)

var ErrInvalidUser = errors.New("invalid user")

func init() {
    // After registration, ErrInvalidUser is byte-for-byte the SAME error value
    // that the other side sees in msg.Err.
    neffos.RegisterKnownError(ErrInvalidUser)
}
```

> `RegisterKnownError` mutates a package-level slice. Call it from `init()` (or otherwise before any `New`/`Dial`); concurrent calls with active connections are not safe.

Server side returns the error from an event:

```go
func onSomething(c *neffos.NSConn, msg neffos.Message) error {
    if somethingBad {
        return shared.ErrInvalidUser
    }
    return nil
}
```

Client side compares against the same value:

```go
func onSomething(c *neffos.NSConn, msg neffos.Message) error {
    switch {
    case errors.Is(msg.Err, shared.ErrInvalidUser):
        // handle the domain error
    case msg.Err != nil:
        // handle any other error
    }
    return nil
}
```

## Dynamic errors (runtime-derived text)

Sometimes the error text depends on runtime state, for example `"user 42 not found"` where `42` is dynamic. A plain sentinel won't match because the text changes each call.

Implement `ResolveError(errorText string) bool` on your error type. neffos will call it to test the incoming text:

```go
type ErrUserNotFound struct {
    ID int
}

func (e *ErrUserNotFound) Error() string {
    return fmt.Sprintf("user %d not found", e.ID)
}

// Make incoming "user N not found" match *ErrUserNotFound.
func (e *ErrUserNotFound) ResolveError(text string) bool {
    return strings.HasPrefix(text, "user ") && strings.HasSuffix(text, " not found")
}

func init() {
    neffos.RegisterKnownError(&ErrUserNotFound{})
}
```

The matched error value is the one you registered (so the receiver does not get the original `ID`). If you need the dynamic context too, send a structured body instead and read it with `payload, err := msg.As[Payload]()`.

See the runnable example at `_examples/03-messaging/known-errors`.

## See also

- [[The ask method|The-ask-method]], using errors as request/response failures
- [[Reconnection|Reconnection]], distinguishing "close" from "transient network failure"
- [[Namespaces|Namespaces]], `ErrBadNamespace` semantics
- [[Close codes and shutdown|Close-codes-and-shutdown]], the close code list and `CloseStatus`
