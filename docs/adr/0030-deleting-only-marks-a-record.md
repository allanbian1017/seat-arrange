# 0030: Deleting only marks a record as deleted

- **Status:** Accepted, 2026-12-28. Supersedes the hourly clean-up in [0008](0008-unix-timestamps.md), the erasing of codes in [0007](0007-long-student-codes.md) and the 30-day wait in [0005](0005-google-email-and-jwt.md)
- **Decided by:** The user, in the review of the pull request and in chat (Spec v10, Q27). That this also covers student codes and old class links, by Claude

## Context

A deleted chart, or a removed teacher, could be brought back for 30 days. A job that ran once an hour then erased it. That job needed a second date on every record, its own searches, its own rules for what may be erased, and a server that is running.

## Decision

- Deleting sets `deletedAt` on a chart, or `removedAt` on a teacher. Nothing else changes, and no program of ours erases a document.
- A deleted chart stays in its teacher's list of deleted charts, and can be restored at any time. Adding a teacher back brings back their charts, however long ago they were removed.
- There is no clean-up job, and no `deleteAt`.
- The same goes for rounds of student turns: they and their codes stay. The closing time makes both useless.

## Other options

- **Erase after 30 days,** as before. Names of students who left would not stay in the database, but it is a part that has to be right, because it cannot be undone.
- **Firestore's automatic deletion.** No job of ours, but it needs Firestore's own time type (see 0008), and cannot delete a teacher's charts together with the teacher.

## Consequences

- Less code, and no part of the server can destroy data by mistake.
- Names and student numbers in deleted charts stay in the database. If the school or a parent asks for them to be erased, someone has to do it by hand in the Google Cloud console.
- If a removed teacher's address is given to someone else, waiting no longer helps. Allowing it again shows that person the old charts.
- The database only grows. The free 1 GB holds far more charts than one school makes.
