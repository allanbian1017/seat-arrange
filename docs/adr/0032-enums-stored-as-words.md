# 0032: A fixed set of values is an enum in Go, and a word everywhere else

- **Status:** Accepted, 2026-12-29
- **Decided by:** The user, in the review of the pull request. The names, and which values this covers, by Claude

## Context

Whether a round runs, why it ended and where a student stands were plain texts in Go. A typing mistake in one of them compiles, and shows up only as a round that never ends or a page that stays empty.

## Decision

- `turns.Status`, `turns.EndReason` and `domain.TurnState` are types of their own, with a constant for each value. Values start at 1, so one that was forgotten is not taken for a real one. The exception is `EndReason`, where 0 means that the round has not ended.
- `String()` gives the word. `ParseStatus` and `ParseEndReason` turn a word back into a value, and refuse one they do not know.
- The database keeps the words. `repo/round_model.go` changes values into words when it writes, and back when it reads. The types in `domain` do not know how they are stored.
- Pages get the words too, from `handler`.
- `TurnState` has no `Parse…`: it is worked out for every answer and never stored.

## Other options

- **Texts with named constants,** as before. No conversion, but any text is accepted where a status belongs.
- **A type based on text** (`type Status string`). Firestore could store it as it is. But a plain text still fits where a `Status` belongs, and an unknown word from the database goes unnoticed.
- **Storing the numbers.** Nothing to convert, but the numbers say nothing in the Google Cloud console, and adding a value in the middle changes what stored rounds mean.

## Consequences

- A wrong name does not compile, and a damaged round is an error at the moment it is read.
- A new value needs its constant, its word in `String()` and its place in the list of `Parse…`. The tests list every value.
- `repo` needs a type of its own for a stored round; see [0034](0034-stored-models-in-repo.md).
