# 0036: Every change names the revision the page shows

- **Status:** Accepted, 2026-12-29
- **Decided by:** the user, in the review of pull request #11

## Context

A teacher can have a chart open on two computers, and a page hears of news up to 5 seconds late. If one shows the question "End the turns?" while the other ends them and starts new ones, saying yes would end the new round. Cancelling a pick, setting a later closing time and locking all seats have the same problem.

A chart has a `revision` that goes up with every change to it or its round, also when a student chooses. Until now only saving, locking, unlocking and starting turns had to name it.

## Decision

Every change a teacher makes to an open chart names the `revision` the page shows. For an action with a question, that is the one from when the question was asked. If it is not the stored one, the server changes nothing and answers `stale` with the newest chart. This is an optimistic lock.

The database compares the revisions, not our code. `ChartAt` in `server/repo/` asks Firestore for the chart with this name **and** this revision. If the chart has moved on, nothing is found, so there is nothing to change. This is part of the transaction that stores the change, and until it ends Firestore lets nobody else change what it has found. `SaveChart` then stores the chart with the next revision. `changeChart` in `server/usecase/chart.go` does this for all changes. One rule of our linter refuses to compare or count revisions outside `repo/`, and another to save a round without its chart, which would leave the revision as it was (0035).

The page then says that nothing was done, and asks the teacher to load the newest chart with a button. Until then it stays as it is, and nothing can be changed on it, because that would be lost.

Deleting and restoring happen on the list of charts, which shows no revision. They only mark a chart and can be undone, so they name none. Deleting is still refused while turns run. They find the chart by its name alone, with `Chart`.

## Other options

- **The round's link and the student's code,** as this pull request first had it. They tell exactly whether the action still means the same thing, so a teacher is never refused without need. But each action needs a check of its own, and a new action can forget it.
- **A second number that only teachers' changes raise.** Students choosing would then refuse nobody, but there would be two numbers to keep apart.
- **Comparing the number in our own code,** inside the transaction. It is safe as well, but only as long as the code does it everywhere.
- **Firestore's own time of the last change, instead of a number.** Firestore cannot store something "only if `revision` is 8", but it can store it "only if this document was last changed at 10:05:03.123456". An earlier version of this pull request did that. No update could get lost, because Firestore [promises](https://cloud.google.com/firestore/docs/reference/rest/v1/projects.databases.documents) that this time grows with every change of the document. But a number is simpler, for these reasons:
  - If only the round changes, such as its closing time, the chart can stay exactly as it was, and Firestore then keeps its old time. So every save also had to raise a counter in the chart.
  - The server learns the new time only after storing, and had to pick it out of Firestore's answer. It knows the next number beforehand.
- **Showing the newest chart at once, without a word.** The teacher might believe that the action had worked.

## Consequences

- One rule for everything, in one place. A new kind of change cannot leave it out, because `changeChart` asks for the revision.
- Firestore finds a chart by its revision with an index, which it makes for every field by itself. So the index of `revision` must stay.
- A teacher is also refused if a student has chosen a seat in the few seconds since the page last heard news, or while a question was open. The teacher loads the newest chart and tries again. This is more likely with short time limits.
- If the round ended by itself because its time ran out, nothing was stored, so the revision is the same. The server then answers `turns_ended`, and the page shows that the turns are over.
