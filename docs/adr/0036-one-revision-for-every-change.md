# 0036: Every change names the revision the page shows

- **Status:** Accepted, 2026-12-29
- **Decided by:** the user, in the review of pull request #11

## Context

A teacher can have a chart open on two computers, and a page hears of news up to 5 seconds late. If one shows the question "End the turns?" while the other ends them and starts new ones, saying yes would end the new round. Cancelling a pick, setting a later closing time and locking all seats have the same problem.

A chart has a `revision` that is another one after every change to it or its round, also when a student chooses. Until now only saving, locking, unlocking and starting turns had to name it.

## Decision

Every change a teacher makes to an open chart names the `revision` the page shows. For an action with a question, that is the one from when the question was asked. If it is not the stored one, nothing is changed, and the server answers `stale` with the newest chart. This is an optimistic lock.

The database enforces it, not our code. Firestore keeps the time of the last change of every document, in microseconds, and can store something only if that time is still a given one. So the `revision` is this time. `SaveChart` always sends the one from the page along, and Firestore refuses the whole transaction if it is another by now. No code in `usecase/` compares or counts revisions, and a rule of our linter keeps it that way (0035).

Firestore does not count a save that changes nothing in a document as a change. A chart can be saved because only its round has changed, so each save also raises a counter in the chart, `saves`, which nothing reads.

The page then says that nothing was done, and asks the teacher to load the newest chart with a button. Until then it stays as it is, and nothing can be changed on it, because that would be lost.

Deleting and restoring happen on the list of charts, which shows no revision. They only mark a chart and can be undone, so they name none. Deleting is still refused while turns run. They replace the revision they have just read.

## Other options

- **The round's link and the student's code,** as this pull request first had it. They tell exactly whether the action still means the same thing, so a teacher is never refused without need. But each action needs a check of its own, and a new action can forget it.
- **A second number that only teachers' changes raise.** Students choosing would then refuse nobody, but there would be two numbers to keep apart.
- **Showing the newest chart at once, without a word.** The teacher might believe that the action had worked.

- **A number of our own, compared in the code of the transaction,** as this pull request had it next. It is safe too, because Firestore locks what a transaction has read. But it holds only as long as our code compares the number, and raises it, everywhere.
- **A number of our own, compared by the database.** Firestore has no `UPDATE … WHERE revision = 8`. The only conditions for a write are whether a document exists, and when it was last changed.

## Consequences

- One rule for everything, in the database. A new kind of change cannot leave it out, because `changeChart` asks for the revision, and every save names one.
- Firestore checks this last, when everything is stored. If the change is not allowed on the stored chart anyway, that is the answer, such as `turns_running`. It comes with the newest chart too, and the page treats it the same.
- A number that never was a revision, which no page sends, may get an error instead of `stale`. Nothing is stored then either.
- A teacher is also refused if a student has chosen a seat in the few seconds since the page last heard news, or while a question was open. The teacher loads the newest chart and tries again. This is more likely with short time limits.
- If the round ended by itself because its time ran out, nothing was stored, so the revision is the same. The server then answers `turns_ended` with the revision the page has, and the page shows that the turns are over. With another revision, it says that nothing was done, as for any change.
