# 0043: Tests are chosen by what they prove, not one for each layer

- **Status:** Accepted, 2026-12-30. Supersedes the part of [0022](0022-each-layer-tested-alone.md) that asks for separate tests of every layer. Keeps [0010](0010-coverage-of-all-tests.md) and [0012](0012-coverage-of-the-server.md) for the coverage report, and the check in [0035](0035-review-remarks-become-checks.md) that some test runs every file
- **Decided by:** The user, in chat, for choosing the simplest reliable check, and for the fast test where a slower one could prove the same. The details, by Claude

## Context

The server has fast tests of its layers, tests on a local Firestore, tests of the whole server, and browser tests. A test for every method, or for a handler that only passes a request on, can repeat what another test already proves. Coverage shows which code ran, but not whether anything checked what it did.

## Decision

- Choose the simplest reliable check that proves the intended behavior and catches important mistakes. Before adding a test, name the mistake it would catch.
- **Rules, refusals and answers get a fast test,** also where a slower test could prove the same: business rules, calculations, edge cases, and what a handler promises, such as who is let in, checks of the request, cookies, the shape of the answer, privacy and errors.
- **Slower tests are for what a fast one cannot show.** Reading, writing, searching, transactions and changes at the same moment are tested on a local Firestore, never with a mock of the database. Browser tests cover the journeys that matter most to teachers and students.
- A handler or use case that only passes a request on needs no test of its own. Neither do the order of calls to a mock or the wording inside the program.
- An existing test is removed only if another one proves the same and would catch the same mistake.
- The coverage report is read for changed code where a mistake would do harm. It is no target: no tests only to raise a number, and no files left out of it. A missing check of important behavior blocks the merge.
- CI still fails if no test runs anything of a file. Changing that needs a new record that supersedes that part of 0035.

## Other options

- **A test for every method or layer, as in 0022.** Easy to count, but it repeats other tests, and holds on to details of how the code is written.
- **Prefer tests through the whole server, and add fast ones only for the rest.** Fewer tests and mocks, but slower runs, and a failure does not say which layer is wrong.
- **Only browser tests.** One kind of test to keep up, but slow, and rare errors are hard to set up.
- **A minimum coverage.** Code that ran is not code that was checked.

## Consequences

- Fewer tests that only repeat others. Whether a test is needed is now a judgement, so a pull request says what its tests prove.
- The kinds of tests and their tools stay as 0022 describes them. This record removes no test and changes nothing in CI.
