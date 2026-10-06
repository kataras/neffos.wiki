## When to use this page

- You're debugging a behavior that doesn't match the docs and want to know what the wire actually does.
- You're considering writing a custom backend (Socket / Upgrader / Dialer) and want to understand the contracts.
- You're benchmarking and want to know where the bottlenecks live.

## The big picture

```mermaid
flowchart TB
    subgraph Server
        S[Server.start dispatch loop]
        BR[broadcaster<br>atomic.Pointer]
        SE[StackExchange<br>optional]
    end
    subgraph "Conn (per connection)"
        RD[reader goroutine<br>startReader]
        WR[Socket writer<br>serialized via mu]
        WM[waitingMessages<br>map ch ↔ wait token]
    end
    subgraph "NSConn (per namespace)"
        RM[rooms map]
        EV[events map]
    end

    RD --> |decoded msg| HM[handleMessage]
    HM --> |fire event| EV
    HM --> |reply| WR
    HM --> |signal Ask waiter| WM
    S --> |broadcast| BR
    BR --> |fan-out| WR
    S <--> |publish/subscribe| SE
```

A neffos process has one **Server**, one **dispatch goroutine** (`Server.start`), and one **reader goroutine** per connection (`Conn.startReader`). Writes are serialized inside the underlying `Socket` via its mutex. Broadcasts use a lock-free atomic-pointer entry table.

The `Socket` interface is the same regardless of which backend upgraded or dialed the connection: `gorilla`, `gobwas` or `coder`. All three implement the optional `SocketCloser`, `SocketPinger` and `SocketReadLimiter` interfaces, so close codes, the heartbeat and the message size limit (below) work the same way on every backend. See [[Upgraders and Dialers|Upgraders-and-dialers]].

## Connection lifecycle (server-side)

```mermaid
sequenceDiagram
    autonumber
    participant Cl as Client
    participant Up as Server.Upgrade
    participant R as reader goroutine
    participant DL as dispatch loop
    participant H as OnConnect

    Cl->>Up: HTTP Upgrade
    Up->>R: spawn startReader
    Up->>DL: s.connect <- c
    Cl->>R: ackBinary ('M')
    R-->>R: handleACK: wait readiness
    Up->>H: s.OnConnect(c)
    H-->>Up: nil or error
    alt OnConnect error
        Up->>R: readiness.unwait(err)
        R-->>Cl: ackNotOKBinary + err text
        R-->>R: exit (defers Close)
    else
        Up->>R: readiness.unwait(nil)
        R-->>Cl: ackIDBinary + Conn.ID
        Note over Cl,R: connection live
    end
```

Why the ack handshake? The server cannot send the connection's ID until `OnConnect` has decided the connection is allowed. Client and server hold their messages in a per-connection queue until the ack completes; once acknowledged, the queue is drained.

Once a connection is live, two more things run alongside the normal read/write flow:

- **Heartbeat.** If `WithTimeout.PingInterval` (or `Struct.SetPingInterval`) is set and the `Socket` implements `SocketPinger`, a dedicated goroutine pings the remote side every interval and closes the connection if no pong arrives within the same interval. See [[Timeouts]].
- **Close frames.** Ending a connection, whether by `Conn.Close`, `Conn.Terminate`, a handler returning a `CloseError`, or a read/write failure, goes through one close path (`closeWithError`) that records the cause (`Conn.Err()`), fires the disconnect and room-leave events, and, when the `Socket` implements `SocketCloser`, writes a real WebSocket close frame with a code and reason before the transport closes. See [[Close codes and shutdown|Close-codes-and-shutdown]].

## Message framing

Every neffos frame is a single `;`-separated tuple (or its binary equivalent):

```
<wait>;<namespace>;<room>;<event>;<isError>;<isNoOp>;<body>
```

- `wait`: the request/response token. Empty for fire-and-forget. Starts with `$` if originated client-side, `#` if it's a confirmation, plain otherwise.
- `namespace` / `room` / `event`: escaped via `;` to `@%!semicolon@%!` so the field separator never collides with user data.
- `isError` / `isNoOp`: `1` or `0`.
- `body`: everything from the seventh `;` to end. Binary frames keep the body in raw bytes.

Native (raw WebSocket) frames are sent unchanged when `Message.IsNative` is true and `Message.wait` is empty, useful for interop with non-neffos clients.

## Ack flow at a glance

```
client                          server
------                          ------
ws open
  --- 'M' ------------------------>   handleACK: wait readiness; OnConnect runs
  <----------------- 'A' + ID ---    server is acknowledged; client unwait(nil)
  (queued frames drain on both sides)
```

If `OnConnect` returns a non-nil error: server sends `'H' + err.Error()` instead of `'A' + ID`; client's `Dial` rejects.

## Server.Broadcast internals

There are three modes:

1. **Default (async).** `Broadcast` calls `broadcaster.broadcast(msgs)`. The broadcaster atomically swaps a fresh `broadcastEntry` into place and closes the previous entry's `done` channel. Each per-connection `waitMessages` goroutine wakes from its waited entry, reads the entry's messages, writes them to the connection, and loops back to wait on the new entry.
2. **SyncBroadcaster=true.** `Broadcast` sends to `s.broadcastMessages`; the dispatch loop iterates connections in order. Strict order, no overlap, slower.
3. **StackExchange configured.** `Broadcast` calls `StackExchange.Publish`. The broker fans out to all interested subscribers (including other neffos instances). The local broadcaster is bypassed.

The atomic.Pointer-based broadcaster lets the writes to `broadcastEntry.messages` happen-before the `close(done)`, which happens-before any receiver's `<-done`. No mutex is held while a receiver is waiting.

## Server.Ask internals

Ask requires a reply, so it needs to know where the reply comes from:

1. The caller generates a unique wait token via `genWait`.
2. The wait token is registered in `s.waitingMessages[wait] = chan Message (buffered 1)`.
3. A `Broadcast` carries `msg.wait` to all clients.
4. Whichever client replies first sends a message with the matching wait; the server's `handleMessage` sees `IsWait()` and pushes to the buffered channel.
5. `Ask` returns the reply (or `ctx.Err()` if the deadline fires first).

The channel is buffered to cap 1 so a replier never blocks if the caller cancelled. A deferred `delete` cleans up the entry in both paths.

## NSConn and Room

A `Conn` owns a `connectedNamespaces map[string]*NSConn`, each `NSConn` owns a `rooms map[string]*Room`. Both maps are guarded by per-conn / per-nsconn `sync.RWMutex`. Joining/leaving a room is an `Ask` to the other side, then a local mutation under the lock.

`forceLeaveAll(isLocal)` is used during `Close` and `DisconnectAll`. It bypasses the remote handshake and fires only the local events. The `replyRoom*` functions handle incoming join/leave messages from the other side.

## Process and waiterOnce

Two small synchronization primitives:

- `process` (per namespace, on a `Conn`): used by `askConnect` to block any concurrent `tryNamespace` for the same namespace until the connect handshake finishes. Idempotent `Done`, lock-free `Wait` after Done.
- `waiterOnce` (per `Conn`): one-shot signal for the "OnConnect has decided" state. Closed once with the outcome of `OnConnect` (nil or error). All subsequent `wait()` calls return immediately.

## See also

- [[The ask method|The-ask-method]], caller-side view of the Ask protocol
- [[Broadcast|Broadcast]], caller-side view of broadcasts
- [[Scale out|Scale-out]], what changes when a StackExchange is configured
- [[Upgraders and dialers|Upgraders-and-dialers]], the `Socket` interface this all sits on
