# Seating chart — Spec v1 · 3d665faf

## Spec

**Goal:** A teacher can turn a student list into a seating chart, adjust it by hand, and hand over a PDF for review.

A first version is already built. Items marked [Proposed] are additions you did not ask for, so strike any you do not want. Q1 to Q5 need your answer.

| | Built today | After this spec is approved |
|---|---|---|
| Behavior | One class, arranged and saved in one browser (file "app.js") | The same, with the answers to Q2 and Q3 applied |
| Interaction | Traditional Chinese, 講台 at the bottom, drag to move or swap (file "i18n.js") | The same, with the number label from Q4 |
| Business logic | Seat by number starts at the bottom right in the default view (file "core.js") | The starting corner follows Q1, and a full room follows Q5 |

**Requirements**
1. When the site is opened for the first time → everything is in Traditional Chinese (source: request)
2. When the site is opened for the first time → the room is 7 columns × 6 rows, with the front of the room at the bottom (source: request)
3. When the teacher imports a list of student numbers and names from Excel, CSV or a paste → those students appear in the class list, ready to seat (source: request, file "app.js")
4. When the teacher moves a student to an empty seat → the student sits there (source: request)
5. When the teacher moves a seated student onto a taken seat → the two swap; if the student had no seat, the person who was there goes back to the "not seated" list (source: file "core.js")
6. When the teacher changes the number of columns or rows → the room changes to that size, for example 7 × 6 or 8 × 5, with no preset buttons (source: request)
7. When a smaller room removes a student's seat → the student goes back to the "not seated" list, and a message says how many were affected (source: file "core.js", file "app.js")
8. When the teacher returns in the same browser → the last layout, view, class list and seating are still there (source: request, file "app.js")
9. When the teacher downloads the PDF → it shows every seat with student number and name, the same way round as on screen (source: request, file "sheet.js")
10. When a list is imported again and at least half of it matches current students by number and name → matching students keep their seats, and a changed name under the same number keeps that seat (source: file "core.js")
11. When fewer than half match → it counts as a different class and replaces the current one; only exact matches keep a seat (source: request, file "core.js")
12. [Proposed] When the teacher picks English → the site and PDF switch to English, and the choice is remembered
13. [Proposed] When the teacher wants a quick start → "seat by number", "shuffle" and "clear seats" are one click each, with undo and redo
14. [Proposed] When a student has no seat → the PDF names them at the foot of the page, so the reviewer sees the gap
15. [Proposed] When the teacher prefers the students' view → a "front at top" button turns the chart around, on screen and in the PDF
16. [Proposed] When an imported list has repeated numbers, missing names or missing numbers → the import window says so before saving
17. [Proposed] When the teacher wants paper → a print button prints the same page as the PDF, A4 landscape

**Constraints**
1. The MVP holds one class at a time (source: request)
2. A student number does not have to be unique. The site warns about repeats but accepts them, and tells students apart by number and name together (source: file "core.js")
3. A chart is saved only in the browser where it was made. It does not appear on another computer (source: file "app.js")
4. If the site is open in two tabs, the tab changed last overwrites what the other saved (source: file "app.js")
5. [Proposed] Student names and numbers are never sent to a server
6. [Proposed] A room is at most 12 columns × 12 rows
7. [Proposed] In Chinese, columns are 直排 and rows are 橫排, because 行 and 列 mean opposite things in Taiwan and mainland China
8. [Proposed] Accounts, sharing between teachers, aisles and seating rules such as "keep these two apart" are outside the MVP
9. [Proposed] Critical assumption: teachers use Chrome. Safari and Firefox are untested, so try both before other teachers rely on the site

**Decisive edge examples**
- 42 seated students, room changed from 7 × 6 to 8 × 5 → the 7 students in the back row go back to "not seated"
- Student 5 leaves and a new student takes number 5 in the same list → the new student gets the old student 5's seat
- The same file is imported twice → nothing is duplicated and nobody moves
- 43 students, 42 seats → see Q5

**External contracts** — changed: none · protected: Excel (.xlsx, .xls) and CSV import, including Big5 files from Traditional Chinese Windows; charts already saved in the browser must still open

**Risk review**

| Risk area | What I found | Handled in |
|---|---|---|
| Unclear request | "Front at bottom" does not say which side student 1 starts from | Q1 |
| Unclear request | "Website" could mean a file on your computer or a link anyone can open | Q3 |
| Unclear request | "Student no" could be 學號 or 座號 | Q4 |
| Conflicts with existing rules or code | Counting columns from the left would change the numbering built today | Q1 |
| Money, data or irreversible actions | Replacing the class, shuffling or clearing cannot be undone after the page is closed or reloaded | Q2 |
| Failures, timing and repeats | Two open tabs can overwrite each other's work | C4 |
| Failures, timing and repeats | Importing the same list twice could have duplicated students; it does not | R10 |
| Failures, timing and repeats | With more students than seats, someone is left out | Q5 |
| Existing records at launch | Charts saved from today's version would not carry over to an online address | Q3 |
| Existing records at launch | PDFs already handed out keep the old column numbers | Q1 |
| Other people or systems | An online version needs a hosting service, and none is chosen | Q3 |

**Open questions / undefined cases**
- Q1 [Decision needed] With 講台 at the bottom, where does "seat by number" put student 1? Recommended: B, because this is the default view and people read from the left
  - A: Bottom right, as built. Columns are numbered 7 to 1 from left to right. Existing charts and PDFs still match
  - B: Bottom left. Columns are numbered 1 to 7 from left to right. In saved charts nobody moves, but column numbers flip, so PDFs already handed out show the old numbers
- Q2 [Decision needed] A teacher replaces, shuffles or clears a seated class, closes the page, and wants the old seating back the next day. Can they get it? Recommended: A, because a replaced class's names do not stay on a shared school computer
  - A: No, as built. Undo works until the page is closed or reloaded. After that they import the list again and reseat by hand
  - B: Yes. Undo still works after reopening, for the last 100 changes or until browser data is cleared. Names from a replaced class stay in the browser that long
- Q3 [Decision needed] How do teachers open the site? Recommended: B, because you asked for a website and it is easier to give to other teachers
  - A: As a folder of files on their computer, as built. Charts already saved open as before
  - B: At an online link. Student data still stays in each teacher's browser. The online version starts empty, so a chart saved today must be imported and arranged again. You would need to choose a host
- Q4 [Decision needed] What should the number be called in Chinese? Recommended: A, the closest match to "student no"
  - A: 學號, as built. The button reads 依學號排座
  - B: 座號. The button reads 依座號排座. Lists headed 學號 or 座號 both still import
- Q5 [Decision needed] With 43 students and 42 seats, who is left out by "seat by number" and "shuffle"? Recommended: A, because the teacher sees a useful chart at once and can add a row
  - A: As built, everyone who fits is seated. "Seat by number" leaves out the highest number, and "shuffle" leaves out someone at random. A message says one student has no seat
  - B: Nobody moves. A message asks the teacher to add a column or row first, then click again

---

## Your review

Write your answers here, or add notes anywhere in this file. Your answers go into Spec v2.

- Q1 (where student 1 starts, A or B):
- Q2 (undo after closing the page, A or B):
- Q3 (files or online link, A or B):
- Q4 (學號 or 座號, A or B):
- Q5 (too many students, A or B):
- [Proposed] items to remove:
- Anything missing or wrong:
