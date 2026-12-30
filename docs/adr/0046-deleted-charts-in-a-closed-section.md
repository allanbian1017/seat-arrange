# 0046: Deleted charts are in a section that starts closed

- **Status:** Accepted, 2026-12-30
- **Decided by:** The user, in chat (Spec v14, Q32). That it is a closed section on the same page, by Claude

## Context

Deleting only marks a chart, and its teacher can restore it at any time ([0030](0030-deleting-only-marks-a-record.md)). Deleted charts were always shown below the others, each with a "Restore" button. So a deleted chart never seemed to be gone, and one wrong click brought it back.

## Decision

- The page with the teacher's charts ends with a line "Deleted charts". It shows the deleted charts, and "Restore", only after the teacher opens it. It is closed again at the next visit, and absent if nothing was deleted.
- It is the browser's own `<details>`, which works with the keyboard and screen readers.
- The question before deleting says where to find the chart afterwards.
- The server still sends deleted charts with the others.

## Other options

- **No way to restore on the page.** Someone with access to Google Cloud would have to undo a wrong delete.
- **A page of its own.** Further out of sight, but it needs an address, a link and a way back for a list that is rarely opened.
- **A question before restoring.** Opening the section already shows that it is on purpose, and a restored chart can be deleted again.

## Consequences

- Restoring takes two clicks.
- [0030](0030-deleting-only-marks-a-record.md) stays as it is: nothing is erased, and everything can be restored.
