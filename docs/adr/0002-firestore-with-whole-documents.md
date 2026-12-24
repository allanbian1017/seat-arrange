# 0002: Firestore, with whole charts and rounds as documents

- **Status:** Accepted, 2026-12-24
- **Decided by:** the plan, as Spec v8 leaves server technology to it

## Context

Charts move from the teacher's browser to their account. Confirming a seat must change the chart and the round of turns together, or not at all. The amount of data is small, and cost matters.

## Decision

Use Firestore, Standard edition in Native mode, in Oregon (`us-west1`). Keep together what is used together: one document per chart, with its students, seats and locks, and one per round, with its codes, queue and picks.

## Other options

- **PostgreSQL on Cloud SQL.** Tables, joins and enforced links, but a fixed charge of roughly $9 to $15 a month for the smallest size, which Google's service guarantee does not cover.
- **A database on the machine itself.** No extra charge, but losing the machine could lose the charts, and backups would be ours to run.
- **Separate documents for each student or seat.** Easier to search across classes, which the spec never needs. Opening or saving a chart would touch many documents.

## Consequences

- Opening a chart is one read, and saving it replaces one document. A `revision` number stops an old copy from overwriting a newer one.
- One transaction covers a confirmed seat. Normal use should fit the free daily allowance.
- Firestore does not enforce a schema or links between documents. The Go types and checks on every write do that instead.
- Finding a student across all classes with one query is not possible.
- The database cannot be moved to another region later without copying the data.
- Tests need a local Firestore, which needs Java.

The fields and a worked example are in the [plan](../student-seat-choice-plan.md#how-the-data-is-stored).
