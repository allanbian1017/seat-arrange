# 0024: One file for each topic, and each interface next to what it is about

- **Status:** Accepted, 2026-12-24. Supersedes the parts of [0021](0021-domain-package-first.md) about where the database and Google interfaces are, and about how `domain` is divided into files
- **Decided by:** The user, in the review of the pull request, for where the interfaces go and that file names show what a file is for. The exact names, and keeping the Firestore code in `repo`, by Claude

## Context

0021 put every interface into `domain`, sorted by layer: all use cases in `usecase.go`, the database in `repo.go`. To learn what can be done with a chart, one had to read two files. The database and Google are not what the site is about, so they did not belong in `domain` either. Names such as `domain.go` and `names.go` did not say what was in the file.

## Decision

- **Topics, not layers.** A file in `domain` holds everything about one topic: the data, the use case interface, and what goes in and comes out. `ChartUsecase` is in `chart.go` next to `Chart`, `AccessUsecase` in `access.go` next to `Teacher`, `CleaningUsecase` in `cleaning.go`, and `TestClock` in `test_clock.go`.
- **`Repo`, `Reader` and `Tx` are in `repo`,** and `GoogleService` is in `service`, each before the code that implements it. `usecase` imports those two packages for the interfaces. `main.go` still hands it the real ones.
- **The same topic has the same file name in every layer,** such as `chart.go` in `domain`, `usecase` and `handler`.
- **A file name says what the file is for.** `names.go` is now `id_generator.go`. `domain.go` is now `duration.go` for lengths of time, and `doc.go` for the text about the package, which is where Go looks for it. The settings moved from `main.go` to `settings.go`.

Defining before implementing, from 0021, stays.

## Other options

- **The interfaces in `repo`, and the Firestore code in a package of its own below it.** Then the use cases would not even be compiled together with Firestore. But it is one more package for one database. The test of the imports already stops a use case from using Firestore directly.
- **`GoogleService` and `Repo` in `usecase`,** next to the code that needs them, as in 0020. The usual advice for Go, but it hides from the reader of `repo` what `repo` has to do.

## Consequences

- Reading one file in `domain` is enough to know what can be done with its topic.
- `usecase` imports `repo` and `service`, so the layers are no longer strangers to each other. A use case could name `repo.Firestore`, but it cannot create one: that needs a Firestore client, which the test of the imports refuses. It has to keep to the interfaces, so that tests can use mocks.
- There is one file of mocks for each package that has interfaces.
