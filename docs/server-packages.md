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
| `uptime.go` | `UptimeUsecase`, which makes up for the time the server was off |
| `cleaning.go` | `CleaningUsecase`, and how long deleted things are kept |
| `test_clock.go` | `TestClock`, which tests use to move the time |
| `id_generator.go`, `link_generator.go` | The making of ids and codes that nobody can guess, and of class links |
| `errors.go` | How a use case refuses |
| `duration.go` | Lengths of time |

The data types are also what is stored.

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
2. **Make the mocks:** `npm run mocks`.
3. **Implement it** in `usecase/`, and in `repo/` if it needs a new query. Test each by itself.
4. **Add the address** in `handler/`, and test it with a mock of the use case.

## One request, from start to end

A student confirms a seat with `POST /c/{link}/confirm`:

1. **`handler`**: `routes.go` finds the address. `begin` notes the time the request arrived and allows 15 seconds. `visitor` reads the browser's cookie. `confirmSeat` reads the code, row and column from the JSON.
2. **`usecase`**: `StudentTurns.Confirm` checks for guessing, then opens one step (a transaction). In it, `turns` works out whose period it is, and `Confirm` checks that the seat is free and fills it.
3. **`repo`**: reads the round and the chart, and stores both together or not at all.
4. **`handler`**: `newTurnResp` turns the result into JSON. If something was refused, `refuse` turns the reason into an HTTP status.

## What goes where

| You want to | Change |
|---|---|
| Allow a page something else, such as a new method | `handler/browser_security.go` |
| Add an address | `handler/routes.go`, and a function in the file for its topic |
| Change the JSON a page sends or gets | The type in `handler/` that ends in `Req` or `Resp` |
| Change what a use case takes or returns | `domain/`, then the package that implements it, then `npm run mocks` |
| Change a rule, such as who may save | `usecase/` |
| Change how periods are worked out | `domain/turns/` |
| Store a new field | The type in `domain/` |
| Add a database query | A method on `Repo` or `Tx` in `repo/repo.go`, then in `repo/firestore.go` or `repo/firestore_step.go` |
| Call another company's service | A new file in `service/`, with the interface first, and one line in `main.go` |
| Add a setting | `settings.go` |

**Names for JSON.** In `handler/`, the type of a request ends in `Req` and the type of an answer in `Resp`, as in `saveChartReq` and `chartListResp`.

**Constructors.** Each part is made by a function that begins with `New`: `handler.New`, `repo.New`, `service.New`, and in `usecase`, which has several parts, `NewCharts`, `NewAccess` and so on. Fields are private. More in [0027](adr/0027-names-for-requests-answers-and-constructors.md).

**File names.** A file is named after its topic, and has the same name in every layer: `chart.go` is in `domain/`, `usecase/` and `handler/`. If no name says what a file is for, it probably holds two things. What only one layer needs has a name of its own, such as `guessing_limit.go` in `usecase/`.

## Rules to keep

- **Handlers decide nothing.** Read the request, call one use case, answer. If an `if` is about charts, turns or teachers, it belongs in `usecase`.
- **Use cases do not know HTTP.** They refuse with a `domain.Error`, which has a kind such as `Conflict` and a code such as `stale`. Only `handler` knows that this means status 409.
- **The repo decides nothing either.** It reads and writes what it is told. It may say "not found", but not "not allowed".
- **All or nothing.** Changes that belong together go in one `Repo.InOneStep`. Do all the reading before the first write, because Firestore requires it. The function may run more than once, so it must not change anything outside itself except its result.
- **The time comes from the request.** Pass `now` along. Never call `time.Now()` in `usecase`. The one exception is `TestClock`, which exists for tests.
- **Never log a class link, a code or a name.** This is why Gin's own logger is left out. When logging an address, use `c.FullPath()`, which says `:link` instead of the real link.
- **Read JSON with `read`, not with Gin's `ShouldBindJSON`.** Ours refuses unknown fields and anything after the end.

## Two shortcuts

These bend the usual textbook layers, on purpose:

- `domain.Content` and `turns.Pick` have both `json` and `firestore` tags. A chart looks the same in the page, the use case and the database, so three copies of the type would only have to be kept equal.
- The JWT that keeps a teacher signed in is made in `usecase/access.go`, not in `service/`. It is a calculation with our own key, and calls nobody.

## Tests

| Tests in | Show | With |
|---|---|---|
| `handler/` | What a request asks of the use cases, and how the result becomes an answer | Mocks of the use cases |
| `usecase/` | The rules | Mocks of the repo and of Google |
| `domain/` | Checks on the data | – |
| `repo/` | Reading, writing, searching and transactions | A local Firestore |
| `server/*_test.go` | A few whole stories, the settings, and the imports | A local Firestore |

Run them all with `npm run test:server`. For the first three, `go test ./domain/... ./usecase ./handler` in `server/` is enough. It needs no Java and takes about a second. More in [0022](adr/0022-each-layer-tested-alone.md).

The mocks in `mocks/` are made from the interfaces with [mockery](https://github.com/vektra/mockery) for [testify](https://github.com/stretchr/testify). Do not edit them. A mock says what it expects, and fails the test on anything else:

```go
s.charts.EXPECT().Open(mock.Anything, byLin(), id).Return(state(), nil)
```

## Style

The code follows [Uber's Go style guide](https://github.com/uber-go/guide/blob/master/style.md). `npm run lint:server` checks it with golangci-lint, and `npm run format:server` fixes the layout. What is checked, and three exceptions, are in [0023](adr/0023-golangci-lint-with-ubers-guide.md).
