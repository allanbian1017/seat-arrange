# 0028: Use cases ask a clock of their own, and take no time as input

- **Status:** Accepted, 2026-12-28. The last consequence, about `Uptime.Awake`, no longer applies since [0033](0033-no-new-period-after-a-server-stop.md)
- **Decided by:** The user, in the review of the pull request. That each use case is given its clock when it is made, by Claude

## Context

The handler noted the time when a request arrived, and passed it to every use case: as a parameter `now`, or inside `Caller`. One request then had one time everywhere, and tests could choose it. But every interface had a parameter that is not about its topic, and a caller could pass a wrong time. When something expires is a rule, so it belongs in the use case.

## Decision

- No use case in `domain/` takes the current time as input. `Caller` holds only who is asking.
- Each use case that needs the time gets a clock when it is made, such as `usecase.NewCharts(store, now)`. `main.go` gives all of them the same one: `time.Now`, or one that tests can move.
- A use case asks once, when it begins, and keeps to that moment. A transaction that runs again uses the same time.
- `repo` and the calculations in `domain/` are still told the time. They do not decide anything by themselves.

## Other options

- **The time from the handler,** as before. One time for the whole request, but see above.
- **Calling `time.Now()` in the use case.** Less to pass around, but a test that a sign-in ends after 12 hours could not be written.
- **The time in the `context`.** It would hide an input that matters, and the compiler could not tell when it is missing.

## Consequences

- The interfaces say only what each use case is about, and handlers know nothing about time.
- One request can now ask the clock twice: when the token is checked, and when the chart is changed. The two differ by the time between them, usually a few milliseconds. No rule compares them.
- Reading the request comes before the clock is asked. A slow upload counts as arriving when it is complete.
- `StudentTurns` asks the clock only after `Uptime.Awake`. That call can move every period to the present after a stop, and a time from before it would be too early for the period that has just begun.
