# Seating chart — Spec v3 · d8faea8c

## Spec

**Goal:** A teacher can turn a student list into a seating chart, adjust it by hand, and hand over a PDF for review.

A first version is already built. All six questions are answered and recorded below. Items marked [Proposed] are additions you did not ask for, so strike any you do not want.

| | Built today | After this spec is approved |
|---|---|---|
| Behavior | Runs from a folder on one computer (file "README.md") | Teachers open a link on the school's web server; student data still stays in each browser |
| Interaction | Traditional Chinese, 講台 at the bottom, drag to move or swap (file "i18n.js") | The same |
| Business logic | In the default view, student 1 starts at the bottom right and columns run 7 to 1 (file "core.js") | Student 1 starts at the bottom left and columns run 1 to 7 |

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
12. When the teacher clicks "seat by number" with the front at the bottom → student 1 sits at the bottom left, and numbers run left to right, one row at a time towards the back (source: Q1)
13. When a chart is shown with the front at the bottom → columns are numbered 1 to 7 from left to right, on screen and in the PDF (source: Q1)
14. When there are more students than seats → everyone who fits is seated and a message says how many are not; "seat by number" leaves out the highest numbers, and "shuffle" leaves out students at random (source: Q5)
15. When a teacher opens the online link → the site works with nothing to install (source: Q3)
16. When a version is ready → you get one folder that someone at the school uploads to the school's web server (source: Q6)
17. When the student number is named in Chinese → it is called 學號 (source: Q4)
18. [Proposed] When the teacher picks English → the site and PDF switch to English, and the choice is remembered
19. [Proposed] When the teacher wants a quick start → "seat by number", "shuffle" and "clear seats" are one click each, with undo and redo
20. [Proposed] When a student has no seat → the PDF names them at the foot of the page, so the reviewer sees the gap
21. [Proposed] When the teacher prefers the students' view → a "front at top" button turns the whole chart around, on screen and in the PDF. Nobody changes seat, so student 1 then appears at the top right
22. [Proposed] When an imported list has repeated numbers, missing names or missing numbers → the import window says so before saving
23. [Proposed] When the teacher wants paper → a print button prints the same page as the PDF, A4 landscape

**Constraints**
1. The MVP holds one class at a time (source: request)
2. A student number does not have to be unique. The site warns about repeats but accepts them, and tells students apart by number and name together (source: file "core.js")
3. A chart is saved only in the browser where it was made. It does not appear on another computer (source: file "app.js")
4. If the site is open in two tabs, the tab changed last overwrites what the other saved (source: file "app.js")
5. Undo works until the page is closed or reloaded. After that, earlier seating cannot be recovered (source: Q2)
6. Charts saved from the folder version do not carry over to the online version, which starts empty (source: Q3)
7. Each update reaches teachers only after someone at the school uploads it. Until the first upload, the site is available only as the folder on this computer (source: Q6, file "README.md")
8. Saved charts belong to the exact web address. Other pages at the same address can read them, and changing the address later, even from http to https, makes the site start empty again (source: url "https://developer.mozilla.org/en-US/docs/Web/API/Window/localStorage")
9. [Proposed] Student names and numbers are never sent to a server
10. [Proposed] A room is at most 12 columns × 12 rows
11. [Proposed] In Chinese, columns are 直排 and rows are 橫排, because 行 and 列 mean opposite things in Taiwan and mainland China
12. [Proposed] Accounts, sharing between teachers, aisles and seating rules such as "keep these two apart" are outside the MVP
13. [Proposed] The school gives the site its own https address, such as a separate subdomain, so other school pages cannot read saved class lists
14. [Proposed] The uploaded folder contains only the site, without the spec, tests or any student list
15. [Proposed] Critical assumption: the school allows a static site on its server. Ask before launch; if it says no, Q6 has to be decided again
16. [Proposed] Critical assumption: teachers use Chrome. Safari and Firefox are untested, so try both before other teachers rely on the site

**Decisive edge examples**
- 42 seated students, room changed from 7 × 6 to 8 × 5 → the 7 students in the back row go back to "not seated"
- Student 5 leaves and a new student takes number 5 in the same list → the new student gets the old student 5's seat
- The same file is imported twice → nothing is duplicated and nobody moves
- 43 students, 42 seats, "seat by number" → student 43 is left out, and the message suggests adding a row or column
- A chart was arranged before the Q1 change → everyone stays in the same place on screen, and only the column numbers flip
- A teacher uses a shared computer → the next person to open the site in that browser sees the class, unless the teacher removed the list first

**External contracts** — changed: none · protected: Excel (.xlsx, .xls) and CSV import, including Big5 files from Traditional Chinese Windows; charts already saved from the folder version must still open in the folder version

**Risk review**

| Risk area | What I found | Handled in |
|---|---|---|
| Unclear request | "Front at bottom" does not say which side student 1 starts from | Q1 |
| Unclear request | "Website" could mean a file on your computer or a link anyone can open | Q3 |
| Unclear request | "Student no" could be 學號 or 座號 | Q4 |
| Conflicts with existing rules or code | Counting columns from the left changes the numbering built today | Q1 |
| Money, data or irreversible actions | Replacing the class, shuffling or clearing cannot be undone after the page is closed or reloaded | C5 |
| Failures, timing and repeats | Two open tabs can overwrite each other's work | C4 |
| Failures, timing and repeats | Importing the same list twice could have duplicated students; it does not | R10 |
| Failures, timing and repeats | With more students than seats, someone is left out | R14 |
| Existing records at launch | Charts saved from today's version do not carry over to the online address | C6 |
| Existing records at launch | PDFs already handed out keep the old column numbers | Q1 |
| Other people or systems | The school has to upload the site, and whether it allows this is unverified. There is no online version until it does | C7 |
| Other people or systems | Other pages at the same school address could read saved class lists | C8 |
| Other people or systems | Anyone with the link can open the site, but a chart shows only in the browser that made it | C3 |

**Open questions / undefined cases**
- Q1 [Decided] With 講台 at the bottom, "seat by number" puts student 1 at the bottom left, and columns are numbered from the left (source: answer "User, chat 2026-12-23")
- Q2 [Decided] For the MVP, seating that was replaced, shuffled or cleared cannot be recovered after the page is closed (source: answer "User, chat 2026-12-23")
- Q3 [Decided] Teachers open the site at an online link. Student data stays in each browser, and the online version starts empty (source: answer "User, chat 2026-12-23")
- Q4 [Decided] The student number is called 學號 (source: answer "User, chat 2026-12-23")
- Q5 [Decided] With more students than seats, everyone who fits is seated. "Seat by number" leaves out the highest numbers and "shuffle" leaves out students at random (source: answer "User, chat 2026-12-23")
- Q6 [Decided] For the MVP, the online version is hosted on the school's own web server (source: answer "User, chat 2026-12-23")

---

## Your review

- [Proposed] items to remove:
- Anything missing or wrong:
- Approve Spec v3 (yes or no): yes, approved in chat on 2026-12-23

Previous versions: [v1](seating-chart-spec-v1.md), [v2](seating-chart-spec-v2.md).
