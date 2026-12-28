# 0029: The sign-in for tests is only in a build of its own

- **Status:** Accepted, 2026-12-28. Supersedes the part of [0011](0011-tests-on-the-real-server.md) about `DEV_SIGN_IN`
- **Decided by:** The user asked in the review of the pull request how to rule out that a stranger uses it. The way to do so, by Claude

## Context

Browser tests cannot use Google's sign-in, so the server has an address where anyone can sign in as anyone. It existed only if `DEV_SIGN_IN=1` was set, and the server refused to start like that unless it used the local test database. So it was closed on the real site. But the code was in the program there, and two settings were all that kept it closed.

## Decision

- `handler/dev_sign_in.go` has the build tag `dev`. Only `go build -tags dev` puts it into the program. `scripts/` and the browser tests build that way.
- The deploy script builds without the tag. In that program the addresses do not exist, and it refuses to start if `DEV_SIGN_IN` is set.
- In a `dev` program both older conditions stay: `DEV_SIGN_IN=1`, and the local test database.

## Other options

- **Only the two settings,** as before. Nothing was open, but a mistake in the settings, or in the code that reads them, would have mattered.
- **A password for that address.** One more secret to keep, for something the real site never needs.
- **No such address: tests sign their own tokens with the key.** Then the tests would have to know how our tokens are made, and nobody could sign in during development.

## Consequences

- Knowing the address, or reading this public repository, gives nobody a way in.
- The program in the browser tests is not exactly the one that goes online. They differ by this one file. The Go tests run on both.
- `npm run test:server` runs the tests of `handler` and of the whole server twice, which takes a few seconds more.
- A test of the sign-in for tests needs the tag, or Go leaves it out without a word.
