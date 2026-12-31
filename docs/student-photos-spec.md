# Student photos in the class list — Spec v3 · afd19c68

## Spec

**Goal:** A teacher can photograph each student from the class list and see the photo there, to put faces to names.

| | Before | After |
|---|---|---|
| Behavior | The site has no photos and never uses the camera | A teacher takes one photo for each student and looks at it in the class list |
| Interaction | Each student is one button with number, name and seat (file "src/teacher/Roster.tsx") | The same button, with a camera icon and an image icon beside it |
| Business logic | The site stores students' names and numbers, and erases nothing (file "docs/adr/0030-deleting-only-marks-a-record.md") | It also stores photos, saves them at once, and really erases them |

**Requirements**
1. When the teacher clicks the camera icon beside a student → the camera starts, and they can take that student's photo (source: request)
2. When the mouse is over the image icon beside a student → that student's photo is shown (source: request)
3. When that student has no photo → a default picture is shown instead (source: request)
4. [Proposed] When the camera window is open → it shows the live picture, then the photo just taken, with "use this photo" and "take again". Only "use this photo" keeps it. A student who has a photo also gets "delete photo" there. Closing the window turns the camera off
5. [Proposed] When a photo is kept → it is one small square picture, about 480 × 480 dots, without sound or location. A student has one photo at a time
6. When the teacher clicks "use this photo" → it is saved at once, apart from "save", from undo and from the check for old copies. If two computers save a photo of the same student, the later one stays (source: Q7)
7. When the connection drops while a photo is sent → the window keeps the photo to try again (source: Q7)
8. [Proposed] When the teacher tries again → there is never a second photo of the student
9. When a photo is retaken, or deleted after a question → the old one is really erased, and nobody can bring it back in the site (source: Q4)
10. When a student with a photo is deleted, the list is cleared or replaced, or the name under their number changes → the page asks before saving, and saving erases the photo. Until then, undo brings everything back. Afterwards, undo brings back the student without the photo (source: Q5)
11. When a chart with photos is deleted → the question before it says that the photos are erased. A restored chart has its names and seats, but no photos (source: Q4, Q6)
12. When student turns run or all seats are locked → photos can still be taken, looked at and deleted (source: Q8)
13. When the teacher taps the image icon or presses Enter on it → the photo is shown. Doing it again, tapping elsewhere or Esc hides it. Screen readers hear whose photo it is, or "no photo yet" (source: Q9)
14. When the camera is refused, missing or used by another program → the window says which of these it is and what to do, with "try again" (source: Q10)
15. When someone asks for a photo → only the signed-in teacher whose chart it is gets it. Not other teachers, not the admin, and never a student or someone with a class link (source: Q3)
16. When the same student is in two charts → each chart has its own photo, and erasing one leaves the other (source: Q11)
17. When the admin removes a teacher → the photos in their charts stay, and nobody can see them in the site. Adding the address again brings them back (source: Q12)
18. [Proposed] When a student is new, or their name was changed, and the chart is not saved yet → the camera icon offers to save the chart first, and the image icon shows the default picture
19. [Proposed] When a student was meanwhile taken off the saved list, or renamed, on another computer → their photo is refused, with a message
20. [Proposed] When a photo exists but cannot be loaded → the page says so. It does not show the default picture, which would look like "no photo"
21. [Proposed] When the teacher clicks, drags or uses the keyboard on a student's number and name → selecting and seating work as today. The two icons never select or move a student

**Constraints**
1. The school, and parents where needed, allow photos of students to be taken by teachers, stored in the United States and passed through Cloudflare (source: Q1)
2. Photos are kept in the database that already holds the charts, one record for each (source: Q2)
3. For charts and removed teachers, deleting still only marks a record, and a chart can be restored at any time (source: file "docs/student-seat-choice-spec.md R50, Q27", file "docs/adr/0030-deleting-only-marks-a-record.md")
4. The planned hosting makes no database backups (source: file "docs/google-cloud.md, on the branch of pull request 13")
5. An erased photo is gone from the site at once, but not yet from Google. For up to 1 hour, someone with access to the Google project's data can still read it. Google then needs about 2 months in general to delete it from its active systems, and up to about 6 months in all, with its own backups (source: url "https://docs.cloud.google.com/firestore/native/docs/pitr", url "https://docs.cloud.google.com/docs/security/deletion")
6. [Proposed] A page that is already open on another computer can keep showing an erased photo it had loaded, until that page hears of the change, is reloaded or is closed
7. A chart is one database record of at most 1 MB, sent whole with every save, in requests of at most 1 MB. So photos cannot be kept inside the chart (source: file "server/handler/request.go", file "src/teacher/useSaving.ts", url "https://docs.cloud.google.com/firestore/quotas")
8. The site tells students apart by a hidden ID, which is unique only within one chart. Student numbers may repeat. Importing a list keeps the ID if number and name match. If at least half the list matches, a new name under an old number keeps the ID too (source: file "server/domain/chart.go", file "src/core.ts")
9. Every other change to an open chart is still refused if the page shows an old copy (source: file "docs/adr/0036-one-revision-for-every-change.md")
10. Whoever has access to the Google project's data can read everything in it, photos too (source: Q3, file "docs/student-seat-choice-spec.md C9")
11. Browsers allow the camera only on https pages, or on the computer that runs the site (source: url "https://developer.mozilla.org/en-US/docs/Web/API/MediaDevices/getUserMedia")
12. Tests, videos and examples use a fake camera and drawn pictures, never a real student. Photos are never written to logs (source: request)
13. [Proposed] The seating chart, the PDF, the slips and the student pages do not change, and never contain a photo

**Decisive edge examples**
- A tablet or phone has a front and a back camera → the back one is used, because the teacher points it at the student
- Student 5 leaves, and the teacher edits the list so that a new student has number 5 → the new student gets the old one's seat, as today, but not the photo
- A typing mistake in a name is corrected → the photo is erased when the chart is saved, after the question, and has to be taken again
- A student's number is corrected in the list → they count as a new student, as today, and have no photo
- The teacher exports the PDF of a class with photos → the same PDF as today
- A child's parents say no → the teacher takes no photo, and the default picture stays
- A teacher leaves the school → they should delete their charts first, because their photos would otherwise stay, and come back for anyone who later gets the same email address

**External contracts** — changed: new server addresses for saving, reading and deleting a photo; a new kind of record in the database, and a list of photos in the chart's record · protected: what a page sends to save a chart, import of class lists, the PDF, class links and student codes

Flow:

- Before: the class list shows "A1016 Name, seat"
- After: the same line, then a camera icon and an image icon. Camera icon → live picture → take photo → use this photo. Mouse over the image icon → the photo

**Risk review**

| Risk area | What I found | Handled in |
|---|---|---|
| Unclear request | "Their photo" could mean that students add it themselves; the request puts the camera in the teacher's list | R1 |
| Unclear request | A mouse can hover, but a finger or a keyboard cannot | Q9 |
| Conflicts with existing rules or code | The school's earlier permission did not cover photos | Q1 |
| Conflicts with existing rules or code | "Nothing is erased" would also keep every photo, for good | Q4 |
| Conflicts with existing rules or code | Changes are kept only after "save", and are refused from an old copy | Q7 |
| Conflicts with existing rules or code | The class list is closed while turns run or seats are locked | Q8 |
| Money, data or irreversible actions | Photos need a place to be stored, which could cost money or change the Google setup | Q2 |
| Money, data or irreversible actions | Someone other than the class's teacher could see a photo | Q3 |
| Money, data or irreversible actions | A new student with an old number could show the wrong child's face | Q5 |
| Money, data or irreversible actions | Deleting a chart by mistake loses its photos | Q6 |
| Failures, timing and repeats | The camera is refused, missing or used by another program | Q10 |
| Failures, timing and repeats | The connection drops while a photo is sent | Q7 |
| Failures, timing and repeats | Two computers save a photo of the same student | Q7 |
| Existing records at launch | Students in saved charts have no photo yet | R3 |
| Existing records at launch | Charts deleted before launch have no photos, and restoring them works as today | C3, R3 |
| Other people or systems | A removed teacher's photos stay, or a new person gets the same email address | Q12 |
| Other people or systems | The same student is in the charts of two classes | Q11 |

**Open questions / undefined cases**
- Q1 [Decided] The school, and parents where needed, already allow photos of students to be stored in the United States and to pass through Cloudflare (source: answer "User, chat 2026-12-31")
- Q2 [Decided] Photos are stored in the existing database, next to the charts, one record for each photo (source: answer "User, chat 2026-12-31")
- Q3 [Decided] In the site, only the signed-in teacher whose chart it is sees a photo. People with access to the Google project's data could open it there (source: answer "User, chat 2026-12-31")
- Q4 [Decided] A retaken or deleted photo is really erased (source: answer "User, Coordinator thread 2026-12-31", answer "User, chat 2026-12-31")
- Q5 [Decided] If the student leaves the list or the name changes, saving erases the photo, after a question (source: answer "User, chat 2026-12-31")
- Q6 [Decided] Deleting a chart erases its photos, and the question before it says so (source: answer "User, chat 2026-12-31")
- Q7 [Decided] A photo is saved at once, with "use this photo". Undo and the check for old copies do not cover it. If the connection drops, the window keeps the photo to try again. If two computers save a photo of the same student, the later one stays (source: answer "User, Coordinator thread 2026-12-31", answer "User, chat 2026-12-31")
- Q8 [Decided] Photos can be taken and deleted at any time, also while turns run or all seats are locked (source: answer "User, chat 2026-12-31")
- Q9 [Decided] Without a mouse, a tap or Enter shows the photo, and doing it again, tapping elsewhere or Esc hides it (source: answer "User, chat 2026-12-31")
- Q10 [Decided] If the camera does not work, the window explains why and offers to try again. Files cannot be uploaded (source: answer "User, chat 2026-12-31")
- Q11 [Decided] Each chart has its own photos (source: answer "User, chat 2026-12-31")
- Q12 [Decided] A removed teacher's photos stay unseen and come back with the address (source: answer "User, chat 2026-12-31")
- [Delegated] The look of the icons, of the default picture and of the window, the exact size of photos, and how the server checks and stores them, within the rules above
