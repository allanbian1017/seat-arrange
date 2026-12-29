# 0035: Review remarks become checks where a program can find them

- **Status:** Accepted, 2026-12-29
- **Decided by:** The user, in chat, for turning earlier remarks into tests or linter rules, and for failing when nothing of a file is tested. How each one is checked, by Claude

## Context

The reviews of steps 2 to 4 of the plan found the same kinds of mistakes more than once, such as unclear names and things in the wrong package. The decisions were written down, but nothing noticed when new code went against them.

## Decision

`server/conventions_rules_test.go` holds one rule for each remark, and `TestConventions` runs them on all of the server's own code:

| Rule | What it refuses | Why |
|---|---|---|
| file name | Files named after a kind of thing, such as `usecase.go` or `utils.go` | [0024](0024-one-file-for-each-topic.md) |
| interface | A use case that is not in the file for its topic, and any other interface in `domain`, except `TestClock` | [0024](0024-one-file-for-each-topic.md) |
| clock | A use case that is told the time | [0028](0028-use-cases-have-a-clock.md) |
| time name | An `int64` whose name does not say whether it is a time (`…At`) or a length of time (`…Seconds`) | [0008](0008-unix-timestamps.md) |
| enum | Several texts as constants in `domain`, and a text put straight into a field | [0032](0032-enums-stored-as-words.md) |
| stored model | `firestore` tags outside `repo` | [0034](0034-stored-models-in-repo.md) |
| request and answer | A type with `json` tags in `handler` that does not end in `Req` or `Resp` | [0027](0027-names-for-requests-answers-and-constructors.md) |
| constructor | A part of the server without a `New…` function, or with public fields | [0027](0027-names-for-requests-answers-and-constructors.md) |
| middleware | A function that runs before the handlers, but is not in `middleware.go` or `browser_security.go` | One place shows everything a request passes first |
| pointer | `==` or `!=` between two pointers | It compares places in memory, not what is there |

- Each rule has samples of the mistake and of the right way. A rule without samples fails.
- Two remarks are settings of golangci-lint: `forbidigo` refuses Firestore's `Delete` ([0030](0030-deleting-only-marks-a-record.md)), and `goconst` refuses a repeated text for which a constant exists.
- The coverage report fails if no test runs anything of a file that has code. CI still posts the report then.

Some remarks stay with the reviewer: whether a name is clear, whether something is worth its complexity, and when a test should be a table.

## Other options

- **Only settings of golangci-lint.** It has no rule for most of these, because they are about this project.
- **Rules in the pattern language of `gocritic`.** Short, but it needs a dependency of its own, and cannot look at file names.
- **A linter of our own, as a program.** It could be used elsewhere, but has to be built and run separately. A test already runs before each commit and in CI.
- **A minimum coverage for each file.** Any number would be a guess, and would be reached with tests that check little.

## Consequences

- A mistake of these kinds is found in seconds, and the message says what to do and which record explains it.
- The rules know the code only by its names and types. A text in a map, or a time in a local variable, still gets through.
- If a rule is wrong for a good reason, change the rule here in the open. There is no way to switch it off for one line.
- The tests need `golang.org/x/tools`, the Go team's package for reading Go code. The server itself does not.
