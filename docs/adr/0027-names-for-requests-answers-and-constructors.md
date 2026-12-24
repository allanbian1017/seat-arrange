# 0027: Names for requests, answers and constructors in the server

- **Status:** Accepted, 2026-12-24
- **Decided by:** The user, in the review of the pull request, for `Req`, `Resp` and `New`. How they apply to each package, by Claude

## Context

The types behind the JSON had mixed names, such as `chartView` and `chartSummary`, and many requests and answers had none at all. The parts of the server were put together by filling in public fields. A field that was forgotten showed only when a request needed it.

## Decision

- **Every request with a body has a type ending in `Req`, and every answer one ending in `Resp`,** in `handler/`, in the file for its topic: `saveChartReq`, `chartListResp`. A part of an answer ends in `Resp` too.
- **Each part of the server is made by a function that begins with `New`,** and keeps its fields private.
  - A package with one thing to make has `New`: `handler.New`, `repo.New`, `service.New`.
  - `usecase` makes several, so the name says which: `usecase.NewCharts`, `usecase.NewAccess`.
- **`handler.New` takes two structs,** `UseCases` and `Settings`. A list of seven values would be easy to mix up.

## Other options

- **A copy of each data type for the page,** changed from and into the one in `domain`. The two would be the same field by field. So a `Req` may hold a type from `domain`, as `createChartReq` holds `domain.Content`.
- **Moving `Req` and `Resp` into `domain`.** Use cases would then know what the JSON looks like.

## Consequences

- All JSON that goes in or out can be found by searching for `Req struct` and `Resp struct`.
- Nobody outside a package can change a part after it was made. Tests make a new one instead.
- When a second service joins `service/`, `service.New` needs a longer name.
