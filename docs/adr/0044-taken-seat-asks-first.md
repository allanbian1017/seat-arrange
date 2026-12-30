# 0044: Moving a student onto a taken seat asks first

- **Status:** Accepted, 2026-12-30
- **Decided by:** The user asked in chat for a question before seats are swapped (Spec v14, Q31). That it covers every taken seat, and is one question together with the one about locks, by Claude

## Context

Dropping a student on a taken seat, or clicking one student and then another, swapped the two at once. It is easy to let go one seat too early, and in a full room the change is hard to notice. Only locked students brought a question.

## Decision

- Whatever moves someone else out of their seat by hand asks first. That is a swap, and also a student without a seat who takes the place of another. The question names both.
- Moving to an empty seat, and taking a student off their seat, do not ask. Nobody else is affected.
- If one of them is locked, what the page says about locks is part of the same question. The teacher never answers two in a row.
- Every way to move a student ends in `seatStudent` in `useChart.ts`, so the question is there: for dragging, clicking and the keyboard.

## Other options

- **No question, only undo.** Undo takes a swap back, but only if the teacher notices it.
- **Only for two seated students.** Closest to the words of the request, but losing a seat is a bigger change than swapping one.
- **"Do not ask again".** Faster for many swaps, but one more setting to explain.

## Consequences

- Rearranging a full room takes one more click for each swap.
- The one-click tools still do not ask, unless they move someone who is locked.
