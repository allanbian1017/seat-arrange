# 0011: Tests use the real server, a local Firestore and a clock they can move

- **Status:** Accepted, 2026-12-24. The part about `DEV_SIGN_IN` is superseded by [0029](0029-test-sign-in-in-a-build-of-its-own.md), and who starts the emulator by [0031](0031-makefile-for-the-server.md)
- **Decided by:** Claude, while building the plan, which asks for a local Firestore and for tests that never wait

## Context

The rules that matter most (whose turn it is, two confirmations at once, an old copy overwriting a newer one) depend on database transactions and on time. The shortest turn is 1 minute, and other rules count 12 hours or 30 days.

## Decision

- Run Google's Firestore emulator directly from its Java file. `scripts/firestore.ts` downloads one fixed version, checks its SHA-256 and starts it on a free port.
- Every Go test, and every group of browser tests, gets a server of its own with an empty database, by using a different project name on the same emulator.
- The server takes the time from one replaceable clock. Go tests set it. In a browser test, `POST /dev/clock` moves it forward.
- `DEV_SIGN_IN=1` adds that address and a sign-in without Google. The server refuses to start with it unless it uses the emulator.

## Other options

- **The Firebase command-line tools**, which wrap the same emulator. They add several hundred npm packages for one Java file.
- **A made-up database in the tests.** Faster, but it would not show how transactions really behave.
- **Letting the test send the time with each request.** Simple, but it would put a way to choose the time into the addresses students use.

## Consequences

- Tests need Java 21 or later as well as Go. The first run downloads about 70 MB.
- A new emulator version means changing the name and checksum by hand.
- Google's real sign-in button is not covered by automatic tests. The school trial has to show that it works.
- The emulator is not the real Firestore. It waits for locks differently and has no price limits.
