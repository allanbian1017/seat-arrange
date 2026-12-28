# 0008: Times as UNIX timestamps

- **Status:** Accepted, 2026-12-24. The hourly clean-up is superseded by [0030](0030-deleting-only-marks-a-record.md)
- **Decided by:** the user, in chat (Spec v8, Q26). The plan chose whole seconds

## Context

Opening times, periods and deletion dates are used by the Go server, the database and the pages, on devices that may be set to different time zones.

## Decision

Store and send every time as a UNIX timestamp: a whole number of seconds since 1 January 1970, UTC. Pages turn it into local time.

## Other options

- **Firestore's own time type.** Readable in the Google Cloud console, and needed for Firestore's automatic deletion.
- **Milliseconds.** More exact than needed, because every period starts and ends on a whole second.

## Consequences

- One format everywhere, the same as inside a JWT, and no time zone mistakes between server and page.
- JavaScript counts in milliseconds, so pages must multiply by 1000. This belongs in one shared helper.
- The console shows plain numbers, which are harder to read when looking into a problem.
- Firestore's automatic deletion cannot use these fields. The server's own hourly clean-up deletes old data instead.
