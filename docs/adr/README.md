# Architecture decision records

Why the site is built the way it is. Each record covers one decision, the choices that were turned down, and what follows from it. What the site should do is in the [spec](../student-seat-choice-spec.md), and how to build it is in the [plan](../student-seat-choice-plan.md).

| Record | Decision | Status | Date |
|---|---|---|---|
| [0001](0001-go-server-and-react-website.md) | Go server and React website | Accepted; `net/http` part superseded by 0020 | 2026-12-24 |
| [0002](0002-firestore-with-whole-documents.md) | Firestore, with whole charts and rounds as documents | Accepted | 2026-12-24 |
| [0003](0003-one-free-tier-machine.md) | One free-tier machine in Oregon | Accepted | 2026-12-24 |
| [0004](0004-cloudflare-tunnel.md) | Own domain through a Cloudflare Tunnel | Accepted | 2026-12-24 |
| [0005](0005-google-email-and-jwt.md) | Google email address and JWT for teachers | Accepted | 2026-12-24 |
| [0006](0006-turns-worked-out-from-the-clock.md) | Turns worked out from a stored queue and the clock | Accepted | 2026-12-24 |
| [0007](0007-long-student-codes.md) | Full `shortuuid` student codes | Accepted | 2026-12-24 |
| [0008](0008-unix-timestamps.md) | Times as UNIX timestamps | Accepted | 2026-12-24 |
| [0009](0009-unit-test-coverage-in-ci.md) | Unit test coverage in CI | Superseded by 0010 | 2026-12-24 |
| [0010](0010-coverage-of-all-tests.md) | Coverage of the unit and browser tests together | Accepted | 2026-12-24 |
| [0011](0011-tests-on-the-real-server.md) | Tests use the real server, a local Firestore and a clock they can move | Accepted | 2026-12-24 |
| [0012](0012-coverage-of-the-server.md) | Coverage of the server, in a table of its own | Accepted | 2026-12-24 |
| [0013](0013-qr-codes-drawn-on-the-page.md) | QR codes drawn on the teacher's page | Accepted | 2026-12-24 |
| [0014](0014-student-page-built-on-its-own.md) | The student page is a build of its own | Accepted | 2026-12-24 |
| [0015](0015-deploying-over-googles-gateway.md) | Two shell scripts, copying over Google's gateway | Accepted; `setup.sh` part superseded by 0016 | 2026-12-24 |
| [0016](0016-google-cloud-in-terraform.md) | Google Cloud described in Terraform | Accepted; Cloudflare part superseded by 0018 | 2026-12-24 |
| [0017](0017-website-served-from-the-machine.md) | The website is served from the same machine | Accepted | 2026-12-24 |
| [0018](0018-cloudflare-in-terraform.md) | Cloudflare described in Terraform, without its secrets | Accepted; domain-wide part superseded by 0019 | 2026-12-24 |
| [0019](0019-domain-settings-in-terraform.md) | Terraform may change three settings of the whole domain | Accepted | 2026-12-24 |
| [0020](0020-gin-and-layered-packages.md) | Gin, and the server divided into layers | Accepted | 2026-12-24 |

**Decided by** in each record says who made the choice: the user in chat, the plan where Spec v8 leaves the choice to it (its `[Delegated]` line), or Claude for choices made while building.

**Adding one:** use the next number and the same headings, and add it to this table. Do not rewrite an accepted record when a decision changes. Write a new one, and mark the old one "Superseded by" it.
