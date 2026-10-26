<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/kataras/neffos/main/gh_logo_dark.png">
  <img src="https://raw.githubusercontent.com/kataras/neffos/main/gh_logo.png" alt="neffos: real-time framework for Go" width="433">
</picture>

Welcome to **neffos** - a lightweight real-time framework based on [WebSockets](https://developer.mozilla.org/en-US/docs/Web/API/WebSockets_API) for [Go](https://golang.org).

This wiki is the main source of documentation for **developers** working with (or contributing to) the neffos project.

## Start here

**Getting started**
* [[Installation]]
* [[Getting Started|Getting-started]]
* [[Architecture]]
* [[Examples]]
* [[What's new in v0.0.25|Migrating-to-v0.0.25]]

**Concepts**
* [[Upgraders and Dialers|Upgraders-and-dialers]]
* [[Namespaces]]
* [[Rooms]]
* [[Broadcast]]
* [[Wait for response|The-ask-method]]
* [[Struct handlers|Struct-handlers]]
* [[Connections]]

**Messaging**
* [[Encoding]]
* [[Binary messages|Binary-messages]]
* [[Protobufs]]
* [[Native Websocket Messages|Native-messages]]
* [[Errors]]

**Production**
* [[Authentication]]
* [[Timeouts]]
* [[Reconnection]]
* [[Close codes and shutdown|Close-codes-and-shutdown]]
* [[Debugging]]

**Scale out**
* [[Scale out|Scale-out]]
* [[Choosing a backend|Choosing-a-backend]]
* [[Scale out using Redis|Scale-out-using-redis]]
* [[Scale out using Nats|Scale-out-using-nats]]
* [[Writing a custom StackExchange|Custom-StackExchange]]

## v0.0.25

neffos v0.0.25 adds close codes and a heartbeat, a message size limit, `Conn.Send`, `Server.Shutdown`, a `coder` backend, and a redis stack exchange on go-redis. It requires Go 1.27 and uses its generic methods (`msg.As[T]()`, `c.Conn.Value[T](key)`, `c.AskObject[Reply](...)`, `Struct[T]`) and `encoding/json/v2`; a few v0.0.x signatures change, listed in a table on the migration page. The JavaScript client, neffos.js, moves to 0.3.0 with ESM, CJS and global builds and built-in reconnect. See [[What's new in v0.0.25|Migrating-to-v0.0.25]] for the full list, two-line snippets of the new API, and an old-to-new example path table.
