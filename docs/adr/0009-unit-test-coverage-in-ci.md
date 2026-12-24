# 0009: Unit test coverage in CI

- **Status:** Superseded by [0010](0010-coverage-of-all-tests.md), 2026-12-24
- **Decided by:** the user requested CI coverage and PR comments. The implementation chose the coverage scope and publishing permissions.

## Context

GitHub Actions runs Node unit tests and Playwright browser tests. Reviewers need to see which lines, branches, and functions the unit tests exercise and find the report from the pull request.

## Decision

Use Node's built-in coverage for the TypeScript files under `src/` loaded by unit tests. Format the coverage event as a Markdown table for the Actions summary. When the checks job succeeds, a separate job updates one bot comment on same-repository pull requests with the report and a link to the run. Only the comment job requests write access to pull requests, and it runs without checking out or executing pull request code. Fork and Dependabot runs use the Actions summary.

## Other options

- **Add a hosted coverage service.** It could provide trends and coverage diffs, with an additional integration to maintain.
- **Combine Node and Chromium coverage.** This would cover browser behavior too and requires collecting and mapping coverage from the browser bundle back to TypeScript.
- **Use a privileged workflow to comment on fork PRs.** This adds a second workflow and a trust boundary for passing and validating reports from fork runs.

## Consequences

- CI collects coverage during the existing unit test run with no new npm dependencies or minimum coverage threshold.
- The percentages describe only source files loaded by unit tests. Browser tests continue to run separately.
- A GitHub policy that blocks comment writes still leaves the report in the Actions summary.
