# 0003: One free-tier machine in Oregon

- **Status:** Accepted, 2026-12-24. The new period after a stop is superseded by [0033](0033-no-new-period-after-a-server-stop.md)
- **Decided by:** the user, in chat (Spec v8, Q23 and Q25)

## Context

The server needs somewhere to run. The user prefers a dedicated machine in Google's free tier, and the data does not have to stay in Taiwan.

## Decision

Run the server on one Compute Engine `e2-micro` in Oregon (`us-west1`), with Debian and a standard disk. Google's free machine exists only in three US regions, and Oregon is the closest to Taiwan.

## Other options

- **Cloud Run, started on demand.** The cheapest, at about $0.25 a month for a normal school, but not a dedicated machine, and the first visit after a quiet time can be slow.
- **Cloud Run with one instance always on.** About $10 a month.
- **A machine in Taiwan.** Faster to reach, but not in the free tier.

## Consequences

- The expected cost is about $3.65 a month. The machine is free, but its internet address is not. An IPv6-only address might avoid that charge and has not been checked.
- The machine is always ready, and its price does not grow if strangers flood the site.
- It can tell when it was stopped. After more than 1 minute, the interrupted student gets a new full period (R66).
- While the machine is down, the whole site is down. An update stops it for a few seconds.
- Security updates and restarts are ours to look after. The setup automates them.
- Every request travels to Oregon and back. The school trial will show how that feels.
- The machine holds no charts, so a broken one can be replaced.
