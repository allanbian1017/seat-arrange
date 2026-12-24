# How the Go server is divided into packages

The server in `server/` has four layers. Each one is a Go package with one job. Why it is built this way is in decision record [0020](adr/0020-gin-and-layered-packages.md).

| Layer | Package | Job | Knows about |
|---|---|---|---|
| 1. Handler | `handler/` | HTTP: addresses, cookies, reading requests, writing JSON | Gin |
| 2. Use case | `usecase/` | Business logic: who may do what, and what then happens | Nothing outside our own code, except the JWT package |
| 3. Repo | `repo/` | Reading and writing the database | Firestore |
| 4. Service | `service/` | Calling other companies' services | Google's sign-in check |

One small package is shared by the layers:

| Package | Job |
|---|---|
| `model/` | What is stored: charts and teachers. Also the checks that need only the data itself, such as "is this a valid chart?", and the making of ids |

The rules of student turns will get a package of their own, `turns/`, in [step 4 of the plan](student-seat-choice-plan.md).

`main.go` reads the settings, creates each part and connects them. It is the only place that knows all the packages.

## Who may use whom

```
  handler ───> usecase <─── repo ───> Firestore

  service ───> Google
```

An arrow means "imports". All but `service` also import `model`, and `main.go` imports everything. The important part is the direction: **`usecase` imports neither `repo` nor `service`.** It describes what it needs as Go interfaces, in [`usecase/usecase.go`](../server/usecase/usecase.go), and `main.go` hands it the real ones:

- `usecase.Repo`, which `repo.Repo` fulfils
- `usecase.Google`, which `service.Google` fulfils

So the business logic can be read, and changed, without knowing Firestore or Gin.

A test (`TestPackagesKeepToTheirLayer` in [`packages_test.go`](../server/packages_test.go)) fails if a package imports something from the wrong layer. A new package, or a new outside dependency, has to be added to its list first.

## One request, from start to end

A teacher saves a chart with `PUT /api/charts/{id}`:

1. **`handler`**: `routes.go` finds the address. `begin` notes the time the request arrived and allows 15 seconds. `teacherOnly` checks who is signed in. `saveChart` reads the chart from the JSON.
2. **`usecase`**: `Charts.Save` opens one step (a transaction). In it, `adopt` checks that the chart is valid and that nobody saved a newer one in the meantime.
3. **`repo`**: reads the stored chart, and stores the new one.
4. **`handler`**: `stateView` turns the result into JSON. If something was refused, `refuse` turns the reason into an HTTP status.

## What goes where

| You want to | Change |
|---|---|
| Add an address | `handler/routes.go`, and a function in the file for its topic |
| Change the JSON a page gets | The `…View` type in `handler/` |
| Change a rule, such as who may save | `usecase/` |
| Store a new field | The type in `model/` |
| Add a database query | A method in `usecase.Repo` or `usecase.Tx`, then in `repo/` |
| Call another company's service | A new file in `service/`, an interface in `usecase/`, and one line in `main.go` |
| Add a setting | `readSettings` in `main.go` |

**Files in `usecase/`:** `access.go` (signing in and the list of teachers), `charts.go`, `cleaning.go` (deleting after 30 days) and `clock.go` (a clock that tests can move).

## Rules to keep

- **Handlers decide nothing.** Read the request, call one use case, answer. If an `if` is about charts or teachers, it belongs in `usecase`.
- **Use cases do not know HTTP.** They refuse with a `usecase.Error`, which has a kind such as `Conflict` and a code such as `stale`. Only `handler` knows that this means status 409.
- **The repo decides nothing either.** It reads and writes what it is told. It may say "not found", but not "not allowed".
- **All or nothing.** Changes that belong together go in one `Repo.InOneStep`. Do all the reading before the first write, because Firestore requires it. The function may run more than once, so it must not change anything outside itself except its result.
- **The time comes from the request.** Pass `now` along. Never call `time.Now()` in `usecase`. The one exception is `TestClock`, which exists for tests.
- **Never log a name, nor later a class link or a code.** This is why Gin's own logger is left out. When logging an address, use `c.FullPath()`, which says `:id` instead of the real one.
- **Read JSON with `read`, not with Gin's `ShouldBindJSON`.** Ours refuses unknown fields and anything after the end.

## Two shortcuts

These bend the usual textbook layers, on purpose:

- `model.Content` has both `json` and `firestore` tags. A chart looks the same in the page, the use case and the database, so three copies of the type would only have to be kept equal.
- The JWT that keeps a teacher signed in is made in `usecase/access.go`, not in `service/`. It is a calculation with our own key, and calls nobody.

## Tests

Most server tests are in `server/*_test.go`. They send real requests through all the layers, to a local Firestore, so they do not depend on how the packages are divided. Run them all with `npm run test:server`.
