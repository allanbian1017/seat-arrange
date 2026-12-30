# 0022: Each layer of the server is tested alone, with mocks

- **Status:** Accepted, 2026-12-24. Adds to [0011](0011-tests-on-the-real-server.md), which stays in force for the database and the whole server. Requiring separate tests for each layer is superseded by [0043](0043-evidence-driven-verification.md); the test boundaries and tools remain valid.
- **Decided by:** The user, in the review of the pull request, for the tests of each layer and for `testify/mock`. What stays on Firestore, and making the mocks with `mockery`, by Claude

## Context

Nearly all server tests sent requests through every layer to a local Firestore. They showed that the server works, but not which layer is wrong when it does not, and rare cases such as a broken database were hard to set up.

## Decision

| Package | What its tests show | In place of the rest |
|---|---|---|
| `handler` | What a request asks of the use cases, and how their result becomes an answer | Mocks of the use cases |
| `usecase` | The rules: who may do what, and what is stored | Mocks of the repo and of Google |
| `domain` | Checks that need only the data | Nothing needed |
| `repo` | That documents come back as they were, and that steps do not mix | Nothing: a local Firestore |
| The server itself | A few whole stories, and that the settings are safe | Nothing: a local Firestore |

- The mocks use [`testify/mock`](https://github.com/stretchr/testify/tree/master/mock). [mockery](https://github.com/vektra/mockery) writes them to `server/mocks/` from the interfaces in `domain`; `npm run mocks` runs a fixed version of it. They are in Git, so tests and CI do not need mockery.
- A mock fails the test when it is asked for something unexpected. So a test that expects no `SaveChart` shows that nothing is stored.
- The mocks do not count in the coverage report.

## Other options

- **Mocks everywhere, and no Firestore.** Faster, and no Java. But a mock does whatever the test tells it to. It cannot show that one of two saves at the same moment is refused, or that a search finds the right documents.
- **Writing the mocks by hand.** One tool less, but about 2,400 lines to keep up to date.
- **A simple repo in memory.** Good for long stories, but it would have to imitate transactions, and could be wrong in its own way.

## Consequences

- `go test ./domain/... ./usecase ./handler` in `server/` needs no Java and takes about a second.
- When a test fails, its package says which layer to look at.
- Mocks repeat what the other layer is believed to do. If that is wrong, both sides pass alone. The tests of the whole server, and the browser tests, are there for this.
