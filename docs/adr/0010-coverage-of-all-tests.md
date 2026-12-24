# 0010: Coverage of the unit and browser tests together

- **Status:** Accepted, 2026-12-24. Supersedes [0009](0009-unit-test-coverage-in-ci.md)
- **Decided by:** the user, who asked to count the browser tests and to list files no test loads at 0%. Claude chose the tools and how CI passes the parts on.

## Context

0009 counted only the TypeScript files that the Node unit tests load. The page itself runs in the browser tests, so `src/app.ts` did not appear at all. New code for the page left the numbers unchanged, and its absence could be read as "covered". The coming React screens would all have been missing.

## Decision

- `scripts/coverage.ts` records both kinds of test and makes one report, with lines, branches and functions.
- The JavaScript engine itself records the code, in Node for the unit tests and in Chromium for the browser tests. `monocart-coverage-reports` maps both back to the source files, merges them and adds files that no test loads at 0%.
- The build for the tests holds the source map only while recording. The folder to upload never has one.
- In CI, the two test jobs each record their part. A third job makes the report after both have passed.
- As in 0009, a separate job writes the comment. Only that job may write to pull requests, and it runs no code from them. Fork and Dependabot runs have the report in the Actions summary. There is no minimum.

## Other options

- **Only list the missing files at 0%.** A small change, but the page would look untested although the browser tests use it.
- **Merge Node's and Chromium's recordings ourselves.** No new package, but it means parsing source maps and code ranges, which is hard to get right.
- **Istanbul, which adds counters to the code.** It would count other browsers too, but the tests would run changed code.
- **A hosted service** such as Codecov. It adds trends and marks on changed lines, and another account that receives the code.

## Consequences

- New files show up in the first report, and a drop in the numbers means something.
- One more package for development, with about 40 of its own. None of them reach the website.
- Only Chromium can record. Tests in another browser would not count.
- The Go server from the plan needs its own recording when it arrives.
- If a later build minifies the site, recording needs a build that does not. Minified code maps back only roughly.
