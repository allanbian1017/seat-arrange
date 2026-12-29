# 0036: A change to running turns names its round

- **Status:** Accepted, 2026-12-29
- **Decided by:** Claude, after two remarks in the review of pull request #11

## Context

A teacher can have a chart open on two computers. If one shows the question "End the turns?" while the other ends them and starts new ones, saying yes ended the new round. Cancelling a pick, setting a later closing time and locking all seats, which also ends turns, had the same problem, because the request named only the chart.

Within one round, a pick can be out of date too: the other computer cancels it, and the student chooses again with the new code. Saying yes to the old question then took the new seat away.

## Decision

`turns/end`, `turns/cancel` and `turns/closing` carry the `link` of the round the page shows. If another round runs now, the server answers `turns_ended` with the newest state, as it does when none runs. The page then shows that.

`lock` carries the `link` as well, or none if the page shows no running turns. If turns run that the page does not show, the server answers `turns_running`, so a teacher never ends turns without having been asked.

`turns/cancel` also carries the student's `code`. Every cancelled pick gives the student a new code, so the code says which pick is meant. If it is an older one, the server answers `no_pick`.

## Other options

- **Only checking in the page.** The page hears about a new round up to 5 seconds late.
- **The chart's revision,** as for saving. It goes up whenever a student chooses, so teachers would be refused all the time.
- **The link in the address,** as in `/rounds/{link}/end`. Class links stay out of addresses that teachers use, because addresses are logged more easily than what is sent with them.

## Consequences

- The page and the server have to agree on this field. No page that sends these requests is online yet, so nothing old breaks.
- Starting turns already names the chart's revision, and is refused while turns run, so it needs no link.
