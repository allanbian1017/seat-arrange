# 0034: What is stored has models of its own, in `repo`

- **Status:** Accepted, 2026-12-29. Adds to [0021](0021-domain-package-first.md), where the types in `domain` were also what is stored
- **Decided by:** The user, in the review of the pull request. Doing it for charts and teachers too, not only for rounds, by Claude

## Context

The types in `domain` had `firestore` tags, so one type was both the thing itself and its document. `domain` then knew how things are stored, and every change to one was a change to the other. Enums (0032) already did not fit: the database holds a word.

## Decision

- Types in `domain` have no `firestore` tags.
- `repo` has a model for each document: `chartModel`, `roundModel` and `teacherModel`, each in a file of its own. Only these say what the fields in the database are called.
- `repo` turns a model into the type in `domain` when it reads, and back when it writes. The `Repo` interface still speaks only of types in `domain`, so `usecase` does not notice.
- The documents in the database look the same as before.

## Other options

- **One type for both,** as before. Less code, but see above.
- **A model only for rounds,** which need one for their enums. Two ways of doing the same thing in one package.

## Consequences

- A type in `domain` can change without changing the database, and the other way round.
- A new field has to be added in three places: the type, the model and the conversion. Forgetting one loses the value without an error, so a test in `repo` fills every field, checks that none was left out, and compares what comes back.
- The `json` tags on `domain.Content` and `turns.Pick` stay. They are about pages, not about the database.
