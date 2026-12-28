# 0031: The server's commands are in a Makefile, not in npm

- **Status:** Accepted, 2026-12-28. Supersedes the npm commands in [0023](0023-golangci-lint-with-ubers-guide.md), and the part of [0011](0011-tests-on-the-real-server.md) about who starts the emulator
- **Decided by:** The user, in the review of the pull request and in chat. The shell script for the emulator, by Claude

## Context

The server is written in Go, but its tests, linter and mocks were started with npm, and a Node script started the test database. Someone working only on the server needed Node, and had to look in `package.json` to see what really runs.

## Decision

- `server/Makefile` has the commands: `make test`, `test-quick`, `lint`, `format`, `mocks`, `build` and `coverage`. `make` alone lists them. The npm commands for the server are gone.
- `server/firestore.sh` downloads the emulator, checks its SHA-256, starts it on a free port, and runs a command with it. It needs only bash, curl and Java.
- Whatever checks the website and the server together calls the same `make` commands: the check before each commit, `npm test`, `npm run test:coverage` and GitHub.
- The browser tests still start the emulator from Node, because they keep it running for many tests. They ask `firestore.sh --file` where it is, so its version is in one place.

## Other options

- **Both npm and make.** Two names for the same thing, which can drift apart.
- **Only the plain Go commands in the guide.** Fine for most of them, but the linter's version, the second build and the test database would have to be typed every time.
- **Starting the emulator in the Go tests (`TestMain`).** Then plain `go test ./...` would do. But each package would start one of its own, or they would have to share it in some other way.

## Consequences

- Working on the server needs Go, Java and make. It needs no Node.
- `make` is on macOS and Linux. On Windows it needs WSL, as `firestore.sh` does.
- The oldest supported `make` is 3.81, the one on macOS, so newer features stay out.
