# 0012: Coverage of the server, in a table of its own

- **Status:** Accepted, 2026-12-24. Adds to [0010](0010-coverage-of-all-tests.md)
- **Decided by:** the user, who asked to count the server tests. Claude chose how.

## Context

0010 made one report of the unit and browser tests, and left the server to be added when it arrived.

## Decision

- Record the server with Go's own `-cover`, in the Go tests and in the server that the browser tests run against once they use it.
- Give the server a table of its own with statements, the only thing Go counts. There is no total over the website and the server, because the measures differ.
- The Go tests' job in CI records its part like the others, and the report waits for it.

## Other options

- **Estimate lines from Go's blocks**, to have one table and one total. The number would look exact and would not match what Go's own tools say.
- **Count only the Go tests.** Simpler, but starting and stopping the server, which only the browser tests do, would look untested.

## Consequences

- Both halves of the site are in the report, and a drop in either one shows.
- Making the report needs Go as well as Node.
- Code that runs only against Google, such as the real sign-in, stays low; see [0011](0011-tests-on-the-real-server.md).
