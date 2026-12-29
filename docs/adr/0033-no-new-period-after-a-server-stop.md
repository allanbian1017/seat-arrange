# 0033: No new period after a server stop

- **Status:** Accepted, 2026-12-29. Supersedes the new period after a stop in [0003](0003-one-free-tier-machine.md) and [0006](0006-turns-worked-out-from-the-clock.md)
- **Decided by:** The user, in chat (Spec v11, Q28). Dropping the check once a minute as well, by Claude

## Context

After a stop of more than 1 minute, the server gave the interrupted student a full period again and moved everyone after them. For that it stored every 20 seconds that it was working, compared times before every answer, and kept in each round how far it had been worked through. That is a lot of code for something rare. It also changed times that were already printed on the slips, and afterwards nobody could tell why.

## Decision

- The server does not notice that it was stopped. Opening times, closing times and periods stay as they were set, and only the clock counts.
- A student who lost their time asks the teacher. The teacher can set a later closing time, end the turns and start new ones, or seat the student by hand.
- `UptimeUsecase`, the document `system/heartbeat` and the field `settledAt` are gone.
- The check once a minute is gone too. Every request works out what has happened up to now, so nothing depended on it.
- Two rules still give a student another period: missing the first one (R5), and a pick that the teacher cancels (R6). Neither has to do with the server.

## Other options

- **Making up for a stop,** as before. Fair without anyone's help, but see above.
- **Only telling the teacher that there was a stop.** It still needs the stored times, and the student will ask anyway.

## Consequences

- Times change only because of something a student or the teacher did, so they can be explained.
- A stop during a student's period costs them that time. If they miss the whole period, it counts as a miss like any other, and two misses mean that the teacher seats them (R12).
- The server does nothing between requests, and writes nothing while nobody uses it.
- When turns end by themselves, the database says `running` until the next change to that chart. Whoever looks at it in the Google Cloud console has to compare `closeAt`.
