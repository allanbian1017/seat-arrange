# Architecture decision records

Why the site is built the way it is. Each record covers one decision, the choices that were turned down, and what follows from it. What the site should do is in the [spec](../student-seat-choice-spec.md), and how to build it is in the [plan](../student-seat-choice-plan.md).

| Record | Decision | Status | Date |
|---|---|---|---|
| [0001](0001-go-server-and-react-website.md) | Go server and React website | Accepted; `net/http` part superseded by 0020 | 2026-12-24 |
| [0002](0002-firestore-with-whole-documents.md) | Firestore, with whole charts and rounds as documents | Accepted | 2026-12-24 |
| [0003](0003-one-free-tier-machine.md) | One free-tier machine in Oregon | Accepted; new period after a stop superseded by 0033 | 2026-12-24 |
| [0004](0004-cloudflare-tunnel.md) | Own domain through a Cloudflare Tunnel | Accepted; one address for everything superseded by 0025 | 2026-12-24 |
| [0005](0005-google-email-and-jwt.md) | Google email address and JWT for teachers | Accepted; 30-day wait superseded by 0030 | 2026-12-24 |
| [0006](0006-turns-worked-out-from-the-clock.md) | Turns worked out from a stored queue and the clock | Accepted; check once a minute, and moving after a stop, superseded by 0033 | 2026-12-24 |
| [0007](0007-long-student-codes.md) | Full `shortuuid` student codes | Accepted; erasing codes superseded by 0030 | 2026-12-24 |
| [0008](0008-unix-timestamps.md) | Times as UNIX timestamps | Accepted; hourly clean-up superseded by 0030 | 2026-12-24 |
| [0009](0009-unit-test-coverage-in-ci.md) | Unit test coverage in CI | Superseded by 0010 | 2026-12-24 |
| [0010](0010-coverage-of-all-tests.md) | Coverage of the unit and browser tests together | Accepted | 2026-12-24 |
| [0011](0011-tests-on-the-real-server.md) | Tests use the real server, a local Firestore and a clock they can move | Accepted; `DEV_SIGN_IN` part superseded by 0029, and starting the emulator by 0031 | 2026-12-24 |
| [0012](0012-coverage-of-the-server.md) | Coverage of the server, in a table of its own | Accepted | 2026-12-24 |
| [0013](0013-qr-codes-drawn-on-the-page.md) | QR codes drawn on the teacher's page | Accepted | 2026-12-24 |
| [0014](0014-student-page-built-on-its-own.md) | The student page is a build of its own | Accepted; a code in the address only going to the box superseded by 0041 | 2026-12-24 |
| [0015](0015-deploying-over-googles-gateway.md) | Two shell scripts, copying over Google's gateway | Accepted; `setup.sh` part superseded by 0016, website part by 0026 | 2026-12-24 |
| [0016](0016-google-cloud-in-terraform.md) | Google Cloud described in Terraform | Accepted; Cloudflare part superseded by 0018 | 2026-12-24 |
| [0017](0017-website-served-from-the-machine.md) | The website is served from the same machine | Superseded by 0026 | 2026-12-24 |
| [0018](0018-cloudflare-in-terraform.md) | Cloudflare described in Terraform, without its secrets | Accepted; domain-wide part superseded by 0019, the server's part by 0026 | 2026-12-24 |
| [0019](0019-domain-settings-in-terraform.md) | Terraform may change three settings of the whole domain | Accepted; a fourth added by 0026 | 2026-12-24 |
| [0020](0020-gin-and-layered-packages.md) | Gin, and the server divided into layers | Accepted; `model` and place of the interfaces superseded by 0021 | 2026-12-24 |
| [0021](0021-domain-package-first.md) | Interfaces and models are defined first, in `domain` | Accepted; place of the database and Google interfaces superseded by 0024 | 2026-12-24 |
| [0022](0022-each-layer-tested-alone.md) | Each layer of the server is tested alone, with mocks | Accepted; separate tests of every layer superseded by 0043 | 2026-12-24 |
| [0023](0023-golangci-lint-with-ubers-guide.md) | The server is checked by golangci-lint, with Uber's Go style guide | Accepted; npm commands superseded by 0031 | 2026-12-24 |
| [0024](0024-one-file-for-each-topic.md) | One file for each topic, and each interface next to what it is about | Accepted | 2026-12-24 |
| [0025](0025-website-and-api-apart.md) | The website and the API each have an address of their own | Accepted | 2026-12-24 |
| [0026](0026-website-on-cloudflare.md) | The website is put on Cloudflare with its own program, Wrangler | Accepted | 2026-12-24 |
| [0027](0027-names-for-requests-answers-and-constructors.md) | Names for requests, answers and constructors in the server | Accepted | 2026-12-24 |
| [0028](0028-use-cases-have-a-clock.md) | Use cases ask a clock of their own, and take no time as input | Accepted; the point about `Uptime` superseded by 0033 | 2026-12-28 |
| [0029](0029-test-sign-in-in-a-build-of-its-own.md) | The sign-in for tests is only in a build of its own | Accepted | 2026-12-28 |
| [0030](0030-deleting-only-marks-a-record.md) | Deleting only marks a record as deleted | Accepted | 2026-12-28 |
| [0031](0031-makefile-for-the-server.md) | The server's commands are in a Makefile, not in npm | Accepted | 2026-12-28 |
| [0032](0032-enums-stored-as-words.md) | A fixed set of values is an enum in Go, and a word everywhere else | Accepted | 2026-12-29 |
| [0033](0033-no-new-period-after-a-server-stop.md) | No new period after a server stop | Accepted | 2026-12-29 |
| [0034](0034-stored-models-in-repo.md) | What is stored has models of its own, in `repo` | Accepted | 2026-12-29 |
| [0035](0035-review-remarks-become-checks.md) | Review remarks become checks where a program can find them | Accepted | 2026-12-29 |
| [0036](0036-one-revision-for-every-change.md) | Every change names the revision the page shows | Accepted | 2026-12-29 |
| [0037](0037-going-back-to-complete-versions.md) | Only a version that was completely online can be gone back to | Accepted | 2026-12-29 |
| [0038](0038-qr-codes-read-back-in-tests.md) | Tests read the printed QR codes back | Accepted | 2026-12-29 |
| [0039](0039-database-times-changes.md) | The database keeps the time of a chart's last change | Accepted | 2026-12-29 |
| [0040](0040-docker-compose-for-trying-the-site.md) | Docker Compose runs the site for trying it out | Accepted | 2026-12-30 |
| [0041](0041-own-link-enters-the-code.md) | A student's own link enters the code | Accepted | 2026-12-30 |
| [0042](0042-teacher-locks-one-student.md) | The teacher locks one student with the lock that turns use | Accepted | 2026-12-30 |
| [0043](0043-evidence-driven-verification.md) | Tests are chosen by what they prove, not one for each layer | Accepted | 2026-12-30 |
| [0044](0044-videos-of-changed-steps.md) | A pull request that changes what people do shows it in short videos | Accepted; “N/A” for changes of only look superseded by 0049 | 2026-12-30 |
| [0045](0045-taken-seat-asks-first.md) | Moving a student onto a taken seat asks first | Accepted | 2026-12-30 |
| [0046](0046-deleted-charts-in-a-closed-section.md) | Deleted charts are in a section that starts closed | Accepted | 2026-12-30 |
| [0047](0047-one-change-of-version-at-a-time.md) | Only one change of the server's version at a time | Accepted | 2026-12-31 |
| [0048](0048-inline-styles-for-googles-button.md) | The sign-in page allows inline styles, for Google's button | Accepted | 2026-12-31 |
| [0049](0049-screenshots-of-changed-looks.md) | A pull request that changes only a look shows it in screenshots | Accepted | 2026-12-31 |
| [0050](0050-one-command-removes-the-site.md) | One command removes everything, the database included | Accepted | 2026-12-31 |
| [0051](0051-google-typescript-style-guide.md) | TypeScript follows Google's style guide, checked by Biome | Accepted | 2026-12-31 |

**Decided by** in each record says who made the choice: the user in chat, the plan where Spec v8 leaves the choice to it (its `[Delegated]` line), or Claude for choices made while building.

**Adding one:** use the next number and the same headings, and add it to this table. Do not rewrite an accepted record when a decision changes. Write a new one, and mark the old one "Superseded by" it.
