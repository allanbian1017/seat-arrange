# 0039: The database keeps the time of a chart's last change

- **Status:** Accepted, 2026-12-29
- **Decided by:** the user, in the review of pull request #11

## Context

The list of charts shows when each one was last saved, with the latest first. Three use cases set `UpdatedAt` for this before they stored a chart. A new one could forget it, and the list would then show an old time without any error.

Nothing else uses this time. Whether a page shows the newest chart is decided by the revision (0036).

## Decision

Firestore keeps the time of the last change for every document, and sends it along with each one. `chartFrom` in `server/repo/` puts that time into `UpdatedAt`. It is no longer a field in the database, and no use case sets it. `ChartsOf` sorts the list by it as well, because Firestore's time is much finer than our whole seconds, so two charts saved in the same second are still in the right order. A rule of our linter refuses that (0035).

The server learns this time only when it reads a chart. So the answer to a change no longer has `updatedAt`, which no page used. The list of charts still has it.

All other times still come from the server's clock (0028), because rules depend on them: when a period begins, when a teacher was added, when a student chose. `deletedAt` stays as well, since it says whether a chart is deleted.

## Other options

- **Setting it in the use cases,** as before.
- **Setting it in `SaveChart` and `CreateChart`.** One place instead of three, but `repo/` would need a clock, for a time the database knows already.
- **A field that Firestore fills in when it stores the chart** (`serverTimestamp`). It would stay the same if charts were copied to another database, but it is a second copy of what Firestore keeps anyway.

## Consequences

- No change can forget the time, and there is one field less.
- Every change of the document counts, also one made by hand in Google's console. After copying all charts to another database, the list would show the time of the copy.
- Tests that move the server's clock do not move this time.
