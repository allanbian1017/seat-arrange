# 0035: Review remarks become checks where a program can find them

- **Status:** Accepted, 2026-12-29
- **Decided by:** The user, in chat, for turning earlier remarks into checks, for making them linter rules instead of a test, for doing the same with every later remark, and for failing when nothing of a file is tested. How each one is checked, by Claude

## Context

The reviews of steps 2 to 4 of the plan found the same kinds of mistakes more than once, such as unclear names and things in the wrong package. The decisions were written down, but nothing noticed when new code went against them.

## Decision

`server/conventions/` is a linter of our own, with one rule for each remark. golangci-lint runs it next to its other linters, through its [plugins](https://golangci-lint.run/docs/plugins/module-plugins/). `make lint` builds golangci-lint with the rules in it, as `server/.custom-gcl.yml` describes.

| Rule | What it refuses | Why |
|---|---|---|
| `filename` | Files named after a kind of thing, such as `usecase.go` or `utils.go` | [0024](0024-one-file-for-each-topic.md) |
| `interface` | A use case that is not in the file for its topic, and any other interface in `domain`, except `TestClock` | [0024](0024-one-file-for-each-topic.md) |
| `clock` | A use case that is told the time | [0028](0028-use-cases-have-a-clock.md) |
| `timename` | An `int64` whose name does not say whether it is a time (`StartAt`, not `Start`) or a length of time (`LimitSeconds`) | [0008](0008-unix-timestamps.md) |
| `enum` | Several texts as constants in `domain`, and a text put straight into a field | [0032](0032-enums-stored-as-words.md) |
| `storedmodel` | `firestore` tags outside `repo` | [0034](0034-stored-models-in-repo.md) |
| `reqresp` | A type with `json` tags in `handler` that does not end in `Req` or `Resp` | [0027](0027-names-for-requests-answers-and-constructors.md) |
| `constructor` | A part of the server without a `New…` function, or with public fields | [0027](0027-names-for-requests-answers-and-constructors.md) |
| `middleware` | A function that runs before the handlers, but is not in `middleware.go` or `browser_security.go` | One place shows everything a request passes first |
| `pointer` | `==` or `!=` between two pointers | It compares places in memory, not what is there |

- The rules are tested themselves: `rules_test.go` has samples of each mistake and of the right way. A rule without samples fails.
- The rules look at the server's code, not at its tests.
- `//nolint:conventions // the reason` makes an exception for one line. `nolintlint` refuses one without a reason.
- Two remarks needed only settings of golangci-lint: `forbidigo` refuses Firestore's `Delete` ([0030](0030-deleting-only-marks-a-record.md)), and `goconst` refuses a repeated text for which a constant exists.
- The coverage report fails if no test runs anything of a file that has code. CI still posts the report then.

From now on, every remark in a review gets such a check if at all possible. `AGENTS.md` says how to choose one.

Some remarks stay with the reviewer: whether a name is clear, whether something is worth its complexity, and when a test should be a table.

## Other options

- **Only settings of golangci-lint.** It has no rule for most of these, because they are about this project.
- **A Go test that reads the code.** This was tried first and found the same mistakes. It needed no build, but it was a second place for rules of style, without exceptions for one line, and editors could not show what it found.
- **Rules in the pattern language of `gocritic`.** Short for single expressions, such as comparing pointers. Most of our rules are about how declarations in different places belong together, which it is not made for.
- **A linter as a program of its own.** One more command to run, with its own way to make exceptions.
- **A minimum coverage for each file.** Any number would be a guess, and would be reached with tests that check little.

## Consequences

- A mistake of these kinds is found in seconds, and the message says what to do and which record explains it.
- The rules know the code only by its names and types. A text in a map, or a time in a local variable, still gets through.
- The ready-made golangci-lint does not know our rules. It has to be built from its source, which takes a minute or two the first time, and about 20 seconds after each change of a rule. It also needs the internet. After that, checking takes about a second.
- The version of golangci-lint is in two files, `.golangci-lint-version` and `.custom-gcl.yml`. `make lint` stops if they differ when it builds.
- `conventions/` is a Go module of its own, so the server's `go.mod` does not list what only the linter needs.
