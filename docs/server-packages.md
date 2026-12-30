# How the Go server is divided into packages

The server in `server/` keeps the charts and answers with JSON. The website is separate, at an address of its own; see [0025](adr/0025-website-and-api-apart.md).

The server has four layers, and one package, `domain`, that defines what they do. Each is a Go package with one job. Why it is built this way is in decision records [0020](adr/0020-gin-and-layered-packages.md), [0021](adr/0021-domain-package-first.md) and [0024](adr/0024-one-file-for-each-topic.md).

| Layer | Package | Job | Knows about |
|---|---|---|---|
| 1. Handler | `handler/` | HTTP: addresses, cookies, reading requests, writing JSON | Gin |
| 2. Use case | `usecase/` | Business logic: who may do what, and what then happens | Nothing outside our own code, except the JWT package |
| 3. Repo | `repo/` | Reading and writing the database | Firestore |
| 4. Service | `service/` | Calling other companies' services | Google's sign-in check |

**`domain/` comes first.** It says what the site is about, before anything does the work, and it knows no web and no database. Each file is about one topic:

| File in `domain/` | What it defines |
|---|---|
| `access.go` | Who gets in: `Teacher`, and `AccessUsecase` for signing in and the list of teachers |
| `chart.go` | `Chart` and its parts, `ChartUsecase`, and the checks that need only the chart itself, such as "is this a valid chart?" |
| `round.go` | The teacher's side of student turns: `Round`, the `Plan` it starts from, and `RoundUsecase` |
| `student_turn.go` | The students' side: `Visit`, `Turn` and `StudentTurnUsecase` |
| `test_clock.go` | `TestClock`, which tests use to move the time |
| `id_generator.go`, `link_generator.go` | The making of ids and codes that nobody can guess, and of class links |
| `errors.go` | How a use case refuses |
| `duration.go` | Lengths of time |

What the database holds is not described here. `repo/` has a model of its own for each document, such as `chartModel`, and turns it into the type in `domain/` and back; see [0034](adr/0034-stored-models-in-repo.md).

The rules of student turns have a package of their own, `domain/turns/`. They are pure calculations, such as "whose period is it now?", and are told what time it is.

`settings.go` reads the settings. `main.go` creates each part and connects them. It is the only place that knows all the packages.

## Who may use whom

```
   handler ──> domain <── usecase ──> repo ──> Firestore
      │                      │
     Gin                     └──────> service ──> Google
```

An arrow means "imports". `repo` also imports `domain`, for the data it stores. `domain` imports none of the others. So:

- `handler` calls `domain.ChartUsecase`, and does not know that `usecase.Charts` is behind it.
- `usecase` calls the interfaces `repo.Repo` and `service.GoogleService`. It never names `repo.Firestore`, and does not know Firestore.
- Only `main.go` knows all of them, and hands each one the real thing.

A line such as `var _ domain.ChartUsecase = (*Charts)(nil)` makes the compiler check that a type implements its interface.

A test (`TestPackagesKeepToTheirLayer` in [`packages_test.go`](../server/packages_test.go)) fails if a package imports something from the wrong layer. A new package, or a new outside dependency, has to be added to its list first.

## Adding a feature

1. **Define it in `domain/`,** in the file for its topic: what goes in, what comes out, and a method on the interface. Nothing works yet, but the feature can already be discussed.
2. **Make the mocks:** `make mocks` in `server/`.
3. **Implement it** in `usecase/`, and in `repo/` if it needs a new query. Verify the business rules and persistence contract at the simplest reliable layer.
4. **Add the address** in `handler/`. Test meaningful HTTP contracts with a mock of the use case where an equivalent higher-level test does not already cover them.

## One request, from start to end

A student confirms a seat with `POST /c/{link}/confirm`:

1. **`handler`**: `routes.go` finds the address. `begin` allows 15 seconds for the answer. `visitor` reads the browser's cookie. `confirmSeat` reads the code, row and column from the JSON.
2. **`usecase`**: `StudentTurns.Confirm` checks for guessing, then runs one `Transaction`. In it, `turns` works out whose period it is, and `Confirm` checks that the seat is free and fills it.
3. **`repo`**: reads the round and the chart, and stores both together or not at all.
4. **`handler`**: `newTurnResp` turns the result into JSON. If something was refused, `refuse` turns the reason into an HTTP status.

## Who gets in

Every address under `/charts`, `/teachers` and `/me` is for teachers. They are in a group in `routes.go`. Before any handler of that group runs, `teacherOnly` in [`middleware.go`](../server/handler/middleware.go) does, and it refuses a request that is not from a teacher:

1. **Signing in, once.** The page sends Google's token to `POST /auth/google`. `service.Google` checks Google's signature, that the token is for this site, and that the email address is verified. `Access` looks the address up in the allowed list, and makes a token of our own: a JWT with the address, signed with our key, good for 12 hours. The answer puts it in a cookie that code on the page cannot read.
2. **Every later request.** `teacherOnly` takes the token from the cookie and gives it to `Access.Verify`. That checks our signature, who issued it and when it ends. Then it reads the teacher from the allowed list, so someone who was removed is out at once. If anything is wrong, the answer is 401 and the handler never runs.
3. **Only for the admin.** `/teachers` also has `adminOnly`, which answers 403 to everyone else.
4. **Whose chart it is.** `teacherOnly` hands on only the email address, as a `domain.Caller`. The use case compares it with the chart's owner, and answers 404 for someone else's chart, so nobody learns that it exists.

So the middleware only carries the token. What makes it a good one is decided in `usecase/access.go`. `TestTeacherAddressesAreAllListed` fails when an address is added that is in neither list, and `TestOnlySignedInTeachersGetIn` tries each one without a token and with one that is no longer good.

**Students do not sign in.** Addresses under `/c/` need the class link and the student's own code. `StudentTurns` finds the student by that code, and slows down anyone who tries many codes.

**Signing in without Google**, for tests, is in `handler/dev_sign_in.go`. That file is only in a program built with `-tags dev`. The one on the real site is built without it. More in [0029](adr/0029-test-sign-in-in-a-build-of-its-own.md).

## What goes where

| You want to | Change |
|---|---|
| Check something before the handlers run, such as who is signed in | `handler/middleware.go`, and `handler/routes.go` for which addresses |
| Allow a page something else, such as a new method | `handler/browser_security.go` |
| Add an address | `handler/routes.go`, and a function in the file for its topic |
| Change the JSON a page sends or gets | The type in `handler/` that ends in `Req` or `Resp` |
| Change what a use case takes or returns | `domain/`, then the package that implements it, then `make mocks` |
| Change a rule, such as who may save | `usecase/` |
| Change how periods are worked out | `domain/turns/` |
| Store a new field | The type in `domain/` |
| Add a database query | A method on `Repo` or `Tx` in `repo/repo.go`, then in `repo/firestore.go` or `repo/firestore_transaction.go` |
| Call another company's service | A new file in `service/`, with the interface first, and one line in `main.go` |
| Add a setting | `settings.go` |

**Names for JSON.** In `handler/`, the type of a request ends in `Req` and the type of an answer in `Resp`, as in `saveChartReq` and `chartListResp`.

**Constructors.** Each part is made by a function that begins with `New`: `handler.New`, `repo.New`, `service.New`, and in `usecase`, which has several parts, `NewCharts`, `NewAccess` and so on. Fields are private. More in [0027](adr/0027-names-for-requests-answers-and-constructors.md).

**File names.** A file is named after its topic, and has the same name in every layer: `chart.go` is in `domain/`, `usecase/` and `handler/`. If no name says what a file is for, it probably holds two things. What only one layer needs has a name of its own, such as `guessing_limit.go` in `usecase/`.

## Rules to keep

- **Handlers decide nothing.** Read the request, call one use case, answer. If an `if` is about charts, turns or teachers, it belongs in `usecase`.
- **Use cases do not know HTTP.** They refuse with a `domain.Error`, which has a kind such as `Conflict` and a code such as `stale`. Only `handler` knows that this means status 409.
- **The repo decides nothing either.** It reads and writes what it is told. It may say "not found", but not "not allowed".
- **Nothing is erased.** Deleting saves the record again with the time it was deleted, so it can be restored. Every use case has to look at that field: `Open` answers "not found" for a deleted chart. More in [0030](adr/0030-deleting-only-marks-a-record.md).
- **All or nothing.** Changes that belong together go in one `Repo.Transaction`. Do all the reading before the first write, because Firestore requires it. The function may run more than once, so it must not change anything outside itself except its result.
- **The database compares revisions.** A use case asks for a chart with `ChartAt` and the revision the page shows, and Firestore finds it only if that is still the newest. `SaveChart` stores the next one. Never compare or count them in `usecase/`. More in [0036](adr/0036-one-revision-for-every-change.md).
- **The database keeps the time of a chart's last change.** Firestore knows it of every document, and `repo/` puts it into `UpdatedAt` when it reads a chart. Never set it in `usecase/`. More in [0039](adr/0039-database-times-changes.md).
- **A use case asks its own clock, once, when it begins.** It gets the clock when it is made, and calls `clock.now()`. No interface in `domain/` takes the time from its caller, and nothing calls `time.Now()` directly, so tests can set the clock. `repo` and the rules in `domain/turns/` are still told what time it is. More in [0028](adr/0028-use-cases-have-a-clock.md).
- **Never log a class link, a code or a name.** This is why Gin's own logger is left out. When logging an address, use `c.FullPath()`, which says `:link` instead of the real link.
- **Read JSON with `read`, not with Gin's `ShouldBindJSON`.** Ours refuses unknown fields and anything after the end.

Many of these rules, and the names above, are checked by `make lint`, with a linter of our own in [`conventions/`](../server/conventions/rules.go). It says what to do and which record explains it. When a review finds a mistake that a program could have found, add a rule to `rules.go` and samples to `rules_test.go`. If one line needs an exception, write `//nolint:conventions // the reason`. More in [0035](adr/0035-review-remarks-become-checks.md).

## Two shortcuts

These bend the usual textbook layers, on purpose:

- `domain.Content` and `turns.Pick` have `json` tags, because a chart looks the same in the page and in the use case. How it is stored is separate, in `repo/`.
- The JWT that keeps a teacher signed in is made in `usecase/access.go`, not in `service/`. It is a calculation with our own key, and calls nobody.

## Tests

Choose tests by behavior and risk (ADR [0043](adr/0043-evidence-driven-verification.md)), not by a requirement to test every method or layer separately. The table describes the available test boundaries; keep database integration tests and meaningful contract assertions.

| Tests in | Show | With |
|---|---|---|
| `handler/` | What a request asks of the use cases, and how the result becomes an answer | Mocks of the use cases |
| `usecase/` | The rules | Mocks of the repo and of Google |
| `domain/` | Checks on the data | – |
| `repo/` | Reading, writing, searching and transactions | A local Firestore |
| `conventions/` | That our linter finds each mistake | Samples of code |
| `server/*_test.go` | A few whole stories, the settings and the imports | A local Firestore |

For the first three, `make test-quick` in `server/` is enough. It needs no Java and takes about a second. The others need the local Firestore, which `make test` starts first. More in [0022](adr/0022-each-layer-tested-alone.md).

The mocks in `mocks/` are made from the interfaces with [mockery](https://github.com/vektra/mockery) for [testify](https://github.com/stretchr/testify). Do not edit them. A mock says what it expects, and fails the test on anything else:

```go
s.charts.EXPECT().Open(mock.Anything, byLin(), id).Return(state(), nil)
```

## Commands

The server has a [Makefile](../server/Makefile). Run these in `server/`, or from anywhere else with `make -C server test`. None of them needs npm or Node.

| To | Run | Which is |
|---|---|---|
| Run every test | `make test` | `go test ./...` in `conventions/`, `./firestore.sh go test ./...`, then the same for `. ./handler` with `-tags dev` |
| Run the tests that need no database | `make test-quick` | `go test ./domain/... ./usecase ./handler` |
| Check the style and our own rules | `make lint` | `.bin/golangci-lint run`, built first if needed |
| Fix the layout | `make format` | `.bin/golangci-lint fmt` |
| Make the mocks after changing an interface | `make mocks` | `go generate ./...` |
| Build it as it is on the real site | `make build` | `go build .` |
| Record what the tests use | `make coverage` | `go test` with `-coverprofile` |

[`firestore.sh`](../server/firestore.sh) starts Google's Firestore emulator, runs the command after it, and stops the emulator again. So a single test is `./firestore.sh go test ./repo -run TestChartsOf`. It needs Java 21 or later, and downloads the emulator the first time. To add something to `go test`, use `FLAGS`, as in `make test FLAGS=-race`.

The check before each commit, `npm test` and GitHub call the same `make` commands. More in [0031](adr/0031-makefile-for-the-server.md).

## Style

The code follows [Uber's Go style guide](https://github.com/uber-go/guide/blob/master/style.md). golangci-lint checks it, and fixes the layout. What is checked, and three exceptions, are in [0023](adr/0023-golangci-lint-with-ubers-guide.md).
