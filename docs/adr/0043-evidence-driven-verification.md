# 0043: Evidence-driven verification and recordings of changed user flows

- **Status:** Accepted, 2026-12-30. Partly supersedes [0022](0022-each-layer-tested-alone.md) (requiring separate tests for each layer); keeps [0010](0010-coverage-of-all-tests.md) and [0012](0012-coverage-of-the-server.md) for the combined report
- **Decided by:** Allan, in chat, for the principle and recordings of changed user flows

## Context

The server has fast tests of its layers, tests against local Firestore, tests of the whole server and browser tests. A test of every method or mocked delegation can repeat a contract already proved elsewhere. Coverage shows which code ran, but not whether its behavior was checked. A passing assertion also does not show a reviewer how a changed teacher or student journey feels.

## Decision

- Choose the simplest reliable verification that proves the intended behavior and catches important regressions. Before adding a test, identify the meaningful defect it would catch.
- Use unit tests for business rules, decisions, calculations, important edge cases and regressions where dependencies can be isolated. Test handler contracts such as authorization, request validation, cookies, response shape, privacy and error handling when that is the cheapest reliable check. Do not add tests merely to assert trivial delegation, mock call order or internal wording when the same behavior is already proved.
- Use integration tests for real APIs, persistence, mapping, queries, transactions and concurrency; keep repo tests on local Firestore rather than mocking the database. Use representative end-to-end tests for critical user journeys.
- Keep coverage reporting across all source files. Review changes in coverage and relevant uncovered code in the context of risk; do not add redundant tests or exclude code merely to improve the percentage. Missing verification of critical behavior is a reason to block merge. Coverage alone is neither proof of correctness nor a target. The existing CI zero-coverage-file check remains enforced until changed in a separate PR; do not bypass it.
- Every feature or bug-fix PR that changes a teacher or student user flow must include a short screen recording of the affected journey, using representative synthetic data on the PR revision. For a reproducible UI bug, show before and after under matching conditions where safe and practical; explain any unavailable baseline. Prefer recording the relevant Playwright scenario rather than running a duplicate test. Link a reviewer-accessible recording in the PR, identify the scenario and tested commit, and disclose any recording limitation. Never use real student records, access codes or credentials. Backend-only or documentation changes without a changed user flow do not require a recording.
- Recordings supplement, not replace, executable assertions. If a required recording or meaningful check is missing, explicitly leave it pending rather than claiming the PR is ready for review.

## Other options

- **Require a unit test for every method or layer change.** Easy to count, but may duplicate integration checks or lock in incidental implementation details.
- **Use only E2E tests.** Fewer layers to maintain, but slower or less direct evidence of isolated rules, error responses and database invariants.
- **Require a recording for every PR.** Reviewers gain little from a recording of an invisible change; recordings are required only for changed user flows.
- **Use coverage as the sole merge gate.** Executed statements alone do not establish meaningful assertions or user outcomes.

## Consequences

- Existing critical unit and integration tests stay. Consolidate existing tests only when another surviving check proves the same behavior and would detect the same regression.
- Agents must explain what their checks prove, and provide recordings when user journeys change. No new runner, recording dependency, CI configuration, coverage threshold or test deletion is introduced by this decision's documentation PR.
- Reviewers can assess visible behavior directly while deterministic checks establish correctness.
