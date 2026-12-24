# 0020: Gin, and the server divided into layers

- **Status:** Accepted, 2026-12-24. Supersedes the part of [0001](0001-go-server-and-react-website.md) that chose Go's own `net/http` for the addresses
- **Decided by:** The user, in chat, for Gin and for the four layers. The shared packages, the direction of the imports and the exceptions below, by Claude while building it

## Context

The server was one Go package, with every function able to reach every other. Address handling, rules and database queries were mixed in the same functions. The user knows Gin better than the standard library's router, and wants the usual layers: handler, use case, repo and service.

## Decision

- Addresses are handled by [Gin](https://github.com/gin-gonic/gin) 1.12.
- Four packages: `handler` (HTTP), `usecase` (business logic), `repo` (Firestore) and `service` (other companies' services). `model` holds the types they share, and `turns` stays as it was.
- `usecase` imports neither `repo` nor `service`. It describes what it needs as interfaces, and `main.go` connects them. A test checks the imports of every package.
- Four things are done differently from Gin's defaults:
  - **No logger.** It would write class links into the log.
  - **No `Recovery`.** Go's own server already stops only the request that failed, and does not log its address.
  - **No Gin binding for JSON.** It accepts unknown fields and extra text after the end. Ours refuses both.
  - **`HEAD` is added to every `GET` address,** and a wrong method answers 405, as before.

How to work with it is in [the guide to the packages](../server-packages.md).

## Other options

- **Staying with `net/http`.** It needs no package, and the server used nothing that it lacks. Claude recommended this. The user prefers Gin because they know it.
- **Letting `usecase` import `repo` directly.** Fewer lines, but the business logic would then know Firestore, and could not be read or tested without it.
- **A separate copy of each type for every layer.** The textbook way. A chart looks the same in all of them, so the copies would only have to be kept equal.
- **One interface for each kind of document.** The transactions change charts, rounds and teachers together, so they would need all of them anyway.

## Consequences

- Someone who knows Gin and these layers finds their way quickly, and a rule can be read without HTTP or database code around it.
- The program that is deployed grows from 19 MB to 30 MB. Gin brings 24 more packages into `go.mod`, among them a MongoDB library and an HTTP/3 library that this site does not use. Each one can need security updates.
- One request now passes through three or four files instead of one or two.
- Addresses, answers and stored data stay the same. The existing tests pass with their checks unchanged. The old and the new server were also sent the same 272 requests. The only differences were the wording of plain 404 and 405 texts, a redirect from `//` that is now a 404, a disguised asset address that answers 404 instead of 405, and a missing `Connection: close` after a request that is too large.
