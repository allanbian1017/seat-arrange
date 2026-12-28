# 0023: The server is checked by golangci-lint, with Uber's Go style guide

- **Status:** Accepted, 2026-12-24. The npm commands are superseded by [0031](0031-makefile-for-the-server.md)
- **Decided by:** The user, in the review of the pull request, for the linter and the guide. The list of linters and the exceptions, by Claude

## Context

`npm run lint:server` ran `go vet` and `gofmt`, which find few mistakes and say nothing about style.

## Decision

- `npm run lint:server` runs [golangci-lint](https://golangci-lint.run), set up in `server/.golangci.yml` after [Uber's Go style guide](https://github.com/uber-go/guide/blob/master/style.md). Any finding fails the check before each commit, and CI. `npm run format:server` fixes the layout.
- It includes the linters the guide asks for, and one for each rule that a linter can check. The file names the rule next to each.
- `goimports` is replaced by `gci` and `gofmt`, because it takes our own `seats/…` packages for Go's.
- The version is fixed in `server/.golangci-lint-version`. `go run` fetches it, so nobody has to install it. CI uses the ready-made program of the same version.

Some rules of the guide have no linter. Of those, these are followed: enums start at one, the compiler checks that interfaces are implemented, and structs with several fields are filled in by name. These are **not** followed:

| Rule | Why not |
|---|---|
| `time.Time` for moments | Times are UNIX timestamps everywhere; see [0008](0008-unix-timestamps.md) |
| No embedded types in public structs | `Chart` and `SavedChart` embed `Content`, so its fields are stored and sent without a level in between |
| `_` before private globals | The code did not do this, and no linter checks it, so it would not last |

## Other options

- **Only the five linters the guide names.** Fewer findings, but most of the guide would then depend on whoever reviews.
- **Installing golangci-lint on each computer.** The one on this computer was built with Go 1.23 and cannot read Go 1.27 code. A fixed version avoids this.

## Consequences

- The first run on a computer builds the linter, which takes about half a minute. Later runs take a few seconds.
- Lines are at most 99 columns wide, so some calls take several lines.
- A new version of golangci-lint can find new things, so it is changed on purpose, in the version file.
