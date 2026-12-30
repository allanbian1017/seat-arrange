# 0042: The teacher locks one student with the lock that turns use

- **Status:** Accepted, 2026-12-30
- **Decided by:** The user asked in chat that the teacher can lock a student (Spec v13, Q30). How, by Claude

## Context

A chart already has a list of locked students. The server fills it when turns start and when a student chooses a seat. The teacher could only lock all seats at once, so someone who must sit in front was moved by every shuffle.

## Decision

- When a student who has a seat is selected, the line under the room has "Lock seat" or "Unlock seat". It changes the same list, `locked`.
- The lock therefore works as the others do: shuffling, seating by number and clearing leave the student there, and moving them by hand, a smaller room or a new class list asks first (R8, R9).
- It is a change like any other on the page: undo takes it back, and "save" stores it. The server needed no change, because it already checks this list when saving.
- Unlocking does not ask, also for a seat that a student chose. The teacher clicked on exactly that student, and nobody moves by it.

## Other options

- **A list of its own for locks by the teacher.** The page could then say why someone is locked, but it needs a new field in the database, and every tool would have to look at two lists.
- **A request to the server for each lock, as for all seats.** That one is saved at once because it decides whether turns can start. A single lock decides nothing there.
- **Locking students who have no seat.** There is nothing to hold them in.

## Consequences

- The lock looks the same whoever made it. After unlocking a seat that a student chose, the next shuffle can move them.
- Starting turns locks everyone who has a seat, as before, so locks set by hand cannot be told apart afterwards.
- While turns run, or while all seats are locked, single locks cannot be changed.
