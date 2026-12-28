# 0021: Interfaces and models are defined first, in `domain`

- **Status:** Accepted, 2026-12-24. Supersedes the parts of [0020](0020-gin-and-layered-packages.md) about the `model` package and about where the interfaces are. The place of the database and Google interfaces, and the files in `domain`, are superseded by [0024](0024-one-file-for-each-topic.md)
- **Decided by:** The user, in the review of the pull request

## Context

In 0020, `usecase` held the interfaces it needs from the database and from Google, and `model` held the types that are stored. `handler` used the use cases directly, as Go structs. So there was no one place that says what the server does, and a handler could not be tested without real use cases and a database behind it.

## Decision

- **Define first, then implement.** A new feature starts in `domain`: what goes in, what comes out, and an interface. Only then does another package implement it.
- `domain` replaces `model`. It holds the models (`Chart`, `Teacher`), the inputs and outputs of the use cases (`Caller`, `SavedChart`, `ChartState`), the refusals (`Error`), and every interface between the layers: `AccessUsecase`, `ChartUsecase`, `CleaningUsecase`, `Repo`, `Reader`, `Tx`, `GoogleService` and `TestClock`.
- `usecase`, `repo` and `service` implement those interfaces. A line such as `var _ domain.Repo = (*Repo)(nil)` in each makes the compiler check it.
- `handler` knows only `domain`. No layer imports another layer, and `domain` imports none of them. `main.go` connects them.
- The rules of student turns, in step 4 of the plan, are part of the model, so they go in `domain/turns`.

What a page gets as JSON stays in `handler`, because it is about HTTP.

## Other options

- **Interfaces next to the code that uses them**, as in 0020. This is the usual advice for Go, and keeps each interface small. But the answer to "what does this server do?" is then spread over several packages.
- **One interface for each kind of document.** See 0020: the transactions change several kinds together.

## Consequences

- Reading `domain/` is enough to know what the server can do and what it needs.
- Each layer can be tested alone, with mocks of the others; see [0022](0022-each-layer-tested-alone.md).
- Changing an interface means changing at least three places: `domain`, the package that implements it, and the mocks, which `npm run mocks` makes.
- From a handler, "go to definition" leads to the interface first, and only from there to the code.
