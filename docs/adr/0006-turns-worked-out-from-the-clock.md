# 0006: Turns worked out from a stored queue and the clock

- **Status:** Accepted, 2026-12-24. The check once a minute, and moving periods after a stop, are superseded by [0033](0033-no-new-period-after-a-server-stop.md)
- **Decided by:** the plan, as Spec v8 leaves this to it

## Context

Students choose one at a time in fixed periods. Missed periods, cancelled picks and server stops change the later ones. Turns must go on when the teacher closes the page (R45), and survive a restart.

## Decision

Store only the waiting students with their start times, and the end of the last planned period. Before every answer, and once a minute, the server works out from the clock what has happened since the last time. The time that counts is when a request reached the server.

Pages ask the server for news: every 5 seconds near and during a student's period and on the teacher's page while turns run, and less often otherwise.

## Other options

- **A timer for each period.** A restart would lose the timers, or they would have to be stored and rebuilt.
- **Keeping used periods in the list too.** The first test version did this, and two students' periods overlapped after a cancelled pick.
- **Pushing news to pages over an open connection.** Faster, but it needs its own handling of lost connections. A few seconds are quick enough here.

## Consequences

- A late or repeated check gives the same result, so a restart needs no special repair apart from moving periods after a long stop.
- The rules need no clock or database of their own, so tests can pass in any time and never wait.
- A test version passed timing examples from the spec and 100,000 random rounds without overlapping periods.
- A page can be about 5 seconds behind. The server still refuses a late or wrong choice at once.
