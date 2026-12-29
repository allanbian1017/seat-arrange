# 0036: A change to running turns names its round

- **Status:** Accepted, 2026-12-29
- **Decided by:** Claude, after a remark in the review of pull request #11

## Context

A teacher can have a chart open on two computers. If one shows the question "End the turns?" while the other ends them and starts new ones, saying yes ended the new round. Cancelling a pick and setting a later closing time had the same problem, because the request named only the chart.

## Decision

`turns/end`, `turns/cancel` and `turns/closing` carry the `link` of the round the page shows. If another round runs now, the server answers `turns_ended` with the newest state, as it does when none runs. The page then shows that.

## Other options

- **Only checking in the page.** The page hears about a new round up to 5 seconds late.
- **The chart's revision,** as for saving. It goes up whenever a student chooses, so teachers would be refused all the time.
- **The link in the address,** as in `/rounds/{link}/end`. Class links stay out of addresses that teachers use, because addresses are logged more easily than what is sent with them.

## Consequences

- The page and the server have to agree on this field. No page that sends these requests is online yet, so nothing old breaks.
- Starting turns and locking all seats already name the chart's revision, so they need no link.
