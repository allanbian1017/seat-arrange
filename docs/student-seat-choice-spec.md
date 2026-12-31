# Student seat choice in priority order — Spec v14 · d91c40d9

## Spec

**Goal:** Selected students choose their own seats on a phone, tablet or computer, one at a time in priority order, before the teacher seats everyone else, and nobody can easily take another student's turn. Only signed-in teachers can manage classes.

| | Before | After |
|---|---|---|
| Behavior | Anyone who opens the site can use every tool, on the chart saved in that browser (file "src/app.ts") | Only signed-in teachers can use the tools, and their charts are saved in their account. Selected students choose first on their own devices, then the teacher seats the rest |
| Interaction | One screen with every tool (file "src/app.ts") | The teacher signs in with Google, then uses that screen and chooses the students there; students open a class link, enter a private code and choose only their own seat |
| Business logic | No order between students and no locked seats (file "src/core.ts") | One turn at a time in fixed periods of equal length, between an opening and a closing time the teacher sets; arranged and chosen seats are locked, and the teacher can lock others by hand; turns can start only while the teacher has not locked all seats |

**Requirements**
1. When a selected student has not chosen a seat yet → the students after them cannot choose, unless that student's time runs out (source: request, Q2)
2. When a selected student confirms a seat or their period ends → the next student can choose once their own period starts, even if the student before them finished early (source: request, Q2, Q16)
3. When the teacher shares the permissions → each selected student gets a private code, and enters it on their own device after opening the class link (source: request, Q1, Q21)
4. When someone tries to choose without the code of the student whose turn it is → the server refuses them (source: request, Q1)
5. When a student's turn opens → they have the same time limit as every other selected student. If it runs out, they move to the end of the order and the next turn opens automatically (source: Q2, Q11)
6. When someone else used a student's code → the teacher cancels that pick, the seat becomes free, and the real student gets a new code and the next turn; seats confirmed by others stay (source: Q3)
7. When a student confirms a seat → they cannot change it themselves; after the turns, the teacher can move them by hand (source: Q5)
8. When the teacher uses "shuffle", "seat by number" or "clear seats" after the turns → students who chose a seat stay in it, because it is locked (source: Q4)
9. When the teacher moves a student who chose a seat, removes that seat with a smaller room, or replaces the class list → it works after a warning (source: Q4)
10. When seats were arranged before the turns start → they are locked, so selected students choose only from empty seats (source: Q6)
11. When the teacher has locked all seats → students cannot be selected and turns cannot start until the teacher unlocks, which is possible at any time after a warning (source: Q6, Q10, Q11)
12. When a student runs out of time for the second time → they lose the chance to choose, and the teacher seats them. When nobody is left to choose, the turns end by themselves (source: Q9)
13. When a student looks at the room → taken seats only say "taken", with no names or student numbers (source: Q8, Q18)
14. When the PDF is exported or printed → nothing changes for student turns (source: Q11)
15. When the selected students are finished → the teacher assigns everyone else (source: request)
16. When the teacher wants to start student turns → they choose the selected students on the seating chart screen (source: Q13)
17. When someone opens the teacher's site → they must sign in with Google, using an email address on the allowed list, before they can do anything there (source: Q12)
18. When a teacher is signed in → they can choose a chart, import the class list, change the class name, shuffle, seat by number, clear seats and export the PDF (source: answer "User, chat 2026-12-24")
19. When a teacher has several classes → they have a chart for each, with its own class list, seats and student turns (source: Q14)
20. When a teacher signs in on another computer → the same charts are there (source: Q15)
21. When the teacher sets up student turns → they set the time the class link opens and the time it closes, and students can choose only between them (source: Q14)
22. When the teacher starts the turns → each selected student's fixed period is on their slip, and the student page shows it after they enter their code (source: Q14, Q16)
23. When a student uses their code → it can place only that student. The code belongs to one student in the list and cannot seat, move or remove anyone else (source: answer "User, chat 2026-12-24")
24. When a student keeps the page open after their period or the closing time → they may still see the page, but the server refuses any seat they try to choose (source: answer "User, chat 2026-12-24")
25. When the teacher clicks "save" → the chart is saved to their account (source: Q17)
26. When a page shows an old copy of a chart → it cannot save over the newer one, and it is refreshed to the newest chart (source: Q17)
27. When a student opens the class link → none of those teacher tools are there, and the server refuses any attempt to use them with a student's code (source: answer "User, chat 2026-12-24")
28. When a teacher account has to be added or removed → only the admin can do it; teachers and students cannot (source: answer "User, chat 2026-12-24")
29. [Proposed] When the teacher clicks "choose students" on that screen → they click students in the class list or on the chart. Each one shows a number for their place in the order, and the teacher can change the order or remove a student before starting
30. [Proposed] When the teacher is ready to start → they set the shared time limit, from 1 minute to 7 days, and see every student's period before sharing anything
31. [Proposed] When the teacher changes a chart → the change is saved only when they click "save". The page shows that there are unsaved changes and warns before closing
32. [Proposed] When the teacher starts turns or locks or unlocks all seats → the chart is saved first. Seats chosen by students are saved by the server and never wait for the teacher
33. [Proposed] When a newer copy is saved elsewhere → an open page with no unsaved changes refreshes by itself. A page with unsaved changes says so, and those changes have to be made again after it refreshes
34. [Proposed] When the time between opening and closing is too short for two periods per selected student → the turns cannot start, because Q9 gives each student a second chance. The message says how much time is needed
35. [Proposed] When the closing time comes → the link and codes stop working for good, a page still open says choosing is closed, and the teacher seats everyone who has not chosen. The chart stays in the teacher's account
36. [Proposed] When a cancelled pick leaves too little time → the teacher is told and can set a later closing time
37. [Proposed] When the teacher chooses a student who already has a seat → the site asks before taking them off it, because arranged seats are locked. If the teacher says no, the student is not selected
38. [Proposed] When there are fewer empty seats than selected students → the turns cannot start, and a message says how many seats are missing
39. When the teacher starts → the site shows one class link, and for each student a button that copies their own link and one that copies only their code. All of it can also be printed as slips. Student numbers are not used as codes because classmates may know them (source: Q29)
40. [Proposed] When a code is entered before its period → the student page says "not your turn yet" with the period, and opens for choosing when it starts. After a seat is confirmed, it only shows that seat until the closing time
41. [Proposed] When five wrong codes in a row are entered in the same browser → it waits 30 seconds. Wrong guesses never block anyone on another device
42. [Proposed] When the turns are running → seating and class list tools are off on the teacher's screen. The teacher can still export the PDF, cancel a pick, end the turns early or lock all seats, which also ends the turns
43. [Proposed] When the teacher cancels a pick while someone else is choosing → the real student's turn opens at once, and the interrupted student then starts again with a full time limit. Later periods move back, and student pages show the new times
44. [Proposed] When the turns end early → confirmed seats stay, and the teacher seats the selected students who have not chosen
45. [Proposed] When the teacher closes the page during the turns → the turns continue, and the chosen seats appear when the teacher reopens the chart on any computer
46. [Proposed] When a student's device loses its connection while confirming → a seat counts only once the server has saved it. Confirming again never takes a second seat, and entering the code again shows the result
47. [Proposed] When the server stops → nobody can choose, the teacher cannot save, and the page says so. When it returns, saved charts and seats are intact
48. [Proposed] When a teacher has started turns → only someone signed in with the same email address can cancel a pick or end those turns
49. [Proposed] When a teacher signs in → they see only their own charts, never another teacher's
50. When a teacher deletes a chart → it is no longer shown among their charts. It moves to a section for deleted charts, which stays closed until the teacher opens it, and they can restore it there at any time. Nothing is erased (source: Q27, Q32)
51. [Proposed] When the admin opens the admin page → they see the list of teacher email addresses and can add or remove them, but not the teachers' charts
52. [Proposed] When the admin removes a teacher → that teacher is signed out and refused from then on. Any student turns they are running end, and confirmed seats stay. Adding the same email address again, at any time, gives back access and charts (Q27)
53. [Proposed] When the site is set up → there is one admin, whose Google email address you set on GCP. The admin can also use the teacher tools
54. [Proposed] When the teacher clicks "lock all seats" → nobody can be moved by any tool until the teacher unlocks
55. [Proposed] When the turns are over → arranged seats stay locked like chosen ones, after unlocking too, and undo does not go back to before the turns. Charts that never use student turns work as they do today
56. When the teacher changes the class list → they can add one student, delete one or several, or clear the whole list, besides importing a list (source: Q20)
57. [Proposed] When a deleted student has a seat → the seat becomes free, with the same warning as R9 if it was locked. Clearing the list asks first. Undo brings the students back until the page is closed, and the saved chart changes only when the teacher clicks "save"
58. [Proposed] When the teacher adds a student whose number is already in the list → the site warns but accepts it. The same number and name together are refused
59. [Proposed] When the teacher has locked all seats → the class list cannot be changed until they unlock
60. When a student's code has been accepted → the page shows their own student number, and no student's name (source: Q18)
61. When a student opens the class link on a phone, a tablet or a computer → they can choose a seat in the same way (source: Q21)
62. When codes are made → each one is a full 22-character random code, too long to guess (source: Q19)
63. When a student types a code → capital and small letters count as different, and pasting works. Codes are shown without spaces, and a space that slips in while typing is ignored (source: Q29)
64. When a student opens their own link, or scans the QR code on their slip, which holds the same link → the page goes straight to their turn, with no code to type and no button to press (source: Q29)
65. [Proposed] When a student closes or reloads the page → they open their own link or enter the code again, because the browser does not keep it. On a shared computer, a button clears the page for the next student
66. When the server was stopped, for however long → no period, opening time or closing time changes by itself. A student who lost their time because of it can ask the teacher, who sets a later closing time, starts new turns or seats them by hand (source: Q28)
67. [Proposed] When a teacher has been signed in for 12 hours → they have to sign in again. Unsaved changes stay on the open page meanwhile
68. When a student changes the time on their own device → it makes no difference. Only the server's clock decides whose period it is, and a seat chosen outside the student's period is refused (source: answer "User, PR #5 review 2026-12-24")
69. When the teacher selects a student who has a seat → they can lock that seat, or unlock it. The one-click tools leave a locked student alone, and changing the seat by hand asks first, as for seats that students chose. It is saved with the chart, and undo takes it back (source: Q30)
70. When the teacher moves a student onto a taken seat → the page asks first, and names both students. This covers two students swapping, and a student without a seat taking someone's place. If one of them is locked, the same question says so. Moving to an empty seat does not ask (source: Q31)

**Constraints**
1. The site has no server today. Each chart is saved only in the browser that made it (source: file "README.md", file "src/app.ts")
2. The approved seating chart spec was accepted with student data staying in each browser, names and numbers never sent to a server, and hosting on the school's own web server. Whether the school allows even a site without a server program was still unconfirmed there (source: file "docs/seating-chart-spec.md")
3. Student turns need a server program that checks codes, order and time. You set it up on Google Cloud (GCP), outside the school, and student turns cannot go live before that (source: Q1, Q7)
4. A code proves who holds it, not who they are. A lent or stolen code works until the teacher cancels the pick (source: Q3)
5. Student numbers can repeat within a class, so a code must belong to one student in the list, not to a number (source: file "src/core.ts")
6. Class lists, names, student numbers and charts are stored on GCP. This replaces the rule in the approved seating chart spec that names never leave the browser. Names are still not shown to students (source: Q8, Q15, Q18)
7. [Proposed] The version opened from a folder is no longer made, because it cannot check who is signed in. Copies already handed out keep working on those computers and cannot be switched off
8. [Proposed] Each round of student turns has its own link that cannot be guessed. Starting again later makes a new link and new codes
9. [Proposed] The admin cannot see charts in the site, but anyone you give access to the GCP project's data could read them, so keep that access to as few people as possible
10. The approved seating chart spec left accounts out and holds one class at a time. Google sign-in now adds accounts for teachers and the admin (source: Q12, file "docs/seating-chart-spec.md")
11. [Proposed] Students never sign in. The server stores the email addresses of teachers and the admin
12. The school allows student names and numbers to be stored on GCP in the United States and to pass through Cloudflare (source: Q23)
13. [Proposed] Critical assumption: every selected student can use a phone, tablet or computer with internet access, and the school's network does not block the server. Test this at the school before launch
14. [Proposed] Critical assumption: teachers have Google accounts that may sign in to this site. A school-managed account may need the school's approval, so test one before launch
15. The site runs on one dedicated Google machine, at a "seats" address on your own Cloudflare domain (source: Q25)
16. [Proposed] The domain must be connected before anyone can sign in with Google on the live site. While the one machine is down, the whole site is down
17. An email address is the teacher's account. The Google account ID is not stored (source: Q24)
18. [Proposed] If the school gives a former teacher's email address to someone else while it is still on the allowed list, that person sees the former teacher's charts. The admin should remove teachers who leave, and not allow the address again for someone else, because the charts stay (Q27)

**Decisive edge examples**
- Student 2 enters their code while student 1 is choosing → "not your turn yet"; their page opens for choosing when student 2's own period starts
- Student 1 confirms column 3, row 1 → student 2 sees that seat as taken and cannot swap into it
- 42 seats, 40 already arranged, 3 students selected → the turns cannot start until one more seat is free
- The limit is 10 minutes and student 1 confirms after 10 minutes and 1 second by the server's clock → too late; student 1 is at the end of the order, with one more chance
- 5 students, 10 minutes each, opening at 10:00 → student 2 chooses from 10:10 to 10:20, even if student 1 confirms at 10:02. The link must stay open until at least 11:40, which is two periods for each student
- Student 1 misses 10:00 to 10:10 but keeps the page open → they cannot choose at 10:15. Their second period is 10:50 to 11:00, and the same page and code work then
- Opening at 18:00 with 2 hours each → the site shows that student 4's period would start at midnight, so the teacher can change the times before starting
- A student left the page open and picks a seat one minute after the closing time → refused, and the seat stays empty
- The teacher saves at home, then goes back to a page at school with unsaved changes → the school page cannot save them; it shows the home version
- The teacher exports a PDF and then starts turns → allowed, because only "lock all seats" matters
- Someone signs in with a Google account that is not on the allowed list → they see that they have no access, and no class or tool opens
- A student opens the teacher's address instead of the class link → they see only the sign-in page
- A teacher leaves a signed-in computer unattended → whoever uses it can use the teacher tools, so teachers should sign out
- Student 1's code was stolen, and student 3 is choosing when the teacher cancels the pick → student 1 chooses now, then student 3 starts again
- Student A1016 enters their code on a school computer → the page shows A1016 and their period, no names, and no other student's number
- The teacher clears the list by mistake → undo brings everyone back. If they saved and closed the page, the list has to be imported again
- The server stops from 10:12 to 10:17, during student 2's period → student 2 can still choose until 10:20, and student 3 starts at 10:20 as planned
- Student 2 sets their device's clock from 10:02 to 10:10 → the page still says "not your turn yet". If they send a seat to the server anyway, it is refused and the seat stays empty

**External contracts** — changed: a new server interface for student turns; your Cloudflare domain; Google sign-in for teachers and the admin; an admin page; the whole site is hosted on GCP; the folder version ends; charts move from the browser to the teacher's account, are saved with a button instead of automatically, and also record locks and turns · protected: charts in folder copies already handed out; Excel and CSV import; the PDF

Flow:

- Before: teacher imports the list → teacher seats everyone → PDF
- After: admin adds the teacher's email address → teacher signs in with Google and opens or makes a chart → imports the list → seats anyone who must have a fixed seat → chooses and orders students on the chart screen → sets the opening time, closing time and time limit, and starts → gives each student their own link, or the class link and their private code → students see their time period and choose in turn on their devices → teacher seats the rest → saves → locks all seats → PDF

**Risk review**

| Risk area | What I found | Handled in |
|---|---|---|
| Unclear request | "Locked" could mean for good or until the teacher unlocks | Q10 |
| Unclear request | "Each student should know which time period" could mean a fixed period or an estimate, because turns can finish early | Q16 |
| Conflicts with existing rules or code | The approved seating chart spec hosts the site at the school; it now moves to GCP | Q7, Q13 |
| Conflicts with existing rules or code | The one-click tools would move students out of locked seats today | Q4, Q6 |
| Money, data or irreversible actions | Students' names and numbers leave the teacher's browser and are stored on GCP | Q15 |
| Money, data or irreversible actions | A student confirms a seat, then wants a different one | Q5 |
| Money, data or irreversible actions | The server is open to the internet, so strangers could start turns on it and add to your GCP bill | Q12 |
| Money, data or irreversible actions | Students could reach teacher tools, or teachers could add accounts | R27, R28 |
| Money, data or irreversible actions | Names and numbers in deleted charts, and in those of removed teachers, stay in the database | Q27 |
| Failures, timing and repeats | A student who never chooses returns to the end of the order again and again | Q9 |
| Failures, timing and repeats | A student confirms twice because the connection dropped | Q5, R46 |
| Failures, timing and repeats | Someone else uses a student's code | Q3 |
| Failures, timing and repeats | A student tries to choose from a page left open after their time | R24 |
| Money, data or irreversible actions | A student uses their code to move or remove a classmate | R23 |
| Failures, timing and repeats | The same chart is open on two computers, and an old copy could overwrite newer seats | Q17 |
| Existing records at launch | A PDF was already handed out from an older chart; it stays as it was, and turns can still start | Q11 |
| Existing records at launch | The teacher already arranged some or all seats | Q6 |
| Existing records at launch | Charts saved at the school's address do not appear at a new address | Q13 |
| Other people or systems | Student names and numbers are stored in the United States and pass through Cloudflare | Q23 |
| Other people or systems | Every teacher now depends on Google sign-in and on the admin keeping the list | Q12 |
| Unclear request | "Display the student number only" could mean the student's own number or everyone's | Q18 |
| Money, data or irreversible actions | Showing classmates' names or numbers would reveal who sits where | Q18 |
| Money, data or irreversible actions | Someone tries to guess another student's code | Q19, R41 |
| Money, data or irreversible actions | A teacher deletes or clears students by mistake | Q17, Q20, R57 |
| Failures, timing and repeats | A server stop takes time from the student whose period it is, and nothing makes up for it by itself | Q28 |
| Other people or systems | An allowed email address is later given to another person | Q24, C18 |
| Other people or systems | The site depends on one machine and on Cloudflare | Q25 |
| Failures, timing and repeats | A student changes the clock on their device to choose early or late | R24, R68 |

**Open questions / undefined cases**
- Q1 [Decided] Students choose on their own phones, by opening a class link and entering a private code. A server checks codes and turns. Q21 later added tablets and computers (source: answer "User, chat 2026-12-24")
- Q2 [Decided] Each turn has a time limit set by the teacher. When it runs out, the student moves to the end automatically and the next turn opens (source: answer "User, chat 2026-12-24")
- Q3 [Decided] The code is enough to choose. If someone else used it, the teacher cancels the pick and the real student gets a new code and the next turn. Later picks stay. After the turns, the teacher moves students by hand instead (source: answer "User, chat 2026-12-24")
- Q4 [Decided] A chosen seat is locked. The one-click tools leave it alone, and the teacher can still change it by hand, by room size or by a new class list, after a warning (source: answer "User, chat 2026-12-24")
- Q5 [Decided] A confirmed seat is final for the student. After the turns, the teacher can move them by hand (source: answer "User, chat 2026-12-24")
- Q6 [Decided] Seats that are already arranged are locked. Students can be selected only while the teacher has not locked all seats. The earlier PDF condition was dropped in Q11 (source: answer "User, chat 2026-12-24")
- Q7 [Decided] The server runs on Google Cloud (GCP), and you set it up (source: answer "User, chat 2026-12-24")
- Q8 [Decided] Students do not see who sits in taken seats. Q15 later changed what the server stores (source: answer "User, chat 2026-12-24")
- Q9 [Decided] A student who runs out of time twice loses the chance to choose, and the teacher seats them (source: answer "User, chat 2026-12-24")
- Q10 [Decided] After locking all seats, the teacher can unlock at any time after a warning and let students choose from the empty seats (source: answer "User, chat 2026-12-24")
- Q11 [Decided] Every selected student gets the same time limit. PDF export does not matter; only "lock all seats" stops student turns. Older charts have no such lock, so turns can start on them (source: answer "User, chat 2026-12-24")
- Q12 [Decided] Teachers sign in with Google before using any teacher tool, and only allowed email addresses can do so. Only the admin manages that list (source: answer "User, chat 2026-12-24")
- Q13 [Decided] The whole site moves to GCP, and the seating chart screen has a way for the teacher to choose the selected students. Charts saved at another address do not appear at the new one, so teachers import the class list again. Q15 later moved class lists from the browser to the teacher's account (source: answer "User, chat 2026-12-24")
- Q14 [Decided] A teacher can have several charts. Student choosing is open only for a limited time that the teacher sets, and each selected student knows the time period in which they can choose (source: answer "User, chat 2026-12-24")
- Q15 [Decided] Charts are saved in the teacher's account on GCP, including names and student numbers, and open on any computer. If the admin removes a teacher, their charts are kept. Q27 later dropped deleting them after 30 days (source: answer "User, chat 2026-12-24")
- Q16 [Decided] Each student has a fixed period, known in advance and printed on their slip. It starts at the planned time even if earlier students finish early. A student who misses it gets a second period after the last student. If the teacher cancels a pick, later periods move back (source: answer "User, chat 2026-12-24")
- Q17 [Decided] The teacher saves with a "save" button. An old copy cannot overwrite a newer one and is refreshed to the newest chart (source: answer "User, chat 2026-12-24")
- Q18 [Decided] The student page never shows a name. It shows the student's own number, and taken seats show neither a name nor a number (source: answer "User, chat 2026-12-24")
- Q19 [Decided] Codes stay long, as the "shortuuid" package makes them, so that students cannot guess them and do not try (source: answer "User, chat 2026-12-24")
- Q20 [Decided] The teacher can change the class list: add, delete and clear students (source: answer "User, chat 2026-12-24")
- Q21 [Decided] Students may use a phone, a tablet or a computer (source: answer "User, chat 2026-12-24")
- Q22 [Decided] Only a server stop longer than 1 minute gives a student a new full period. Q28 later dropped this (source: answer "User, chat 2026-12-24")
- Q23 [Decided] Data does not have to stay in Taiwan. Names and numbers may be stored in the United States and pass through Cloudflare (source: answer "User, chat 2026-12-24")
- Q24 [Decided] A teacher is recognized by the verified email address in Google's sign-in, compared with the allowed list. The Google account ID is not stored (source: answer "User, chat 2026-12-24")
- Q25 [Decided] The site runs on one dedicated Google machine in the free tier, at a "seats" address on your own Cloudflare domain (source: answer "User, chat 2026-12-24")
- Q26 [Decided] The server is written in Go and the website in React. Teachers stay signed in with a signed token (JWT), and times are stored as UNIX timestamps (source: answer "User, chat 2026-12-24")
- Q27 [Decided] Deleting only marks a record as deleted. Nothing is erased from the database, for charts and for removed teachers alike (source: answer "User, chat 2026-12-28")
- Q28 [Decided] Opening times, closing times and periods stay as they were set when the server stops. Nothing recovers by itself; the student asks the teacher (source: answer "User, chat 2026-12-29")
- Q29 [Decided] Codes are shown without spaces, because those confuse students. The teacher can copy a student's code, or a link with the code in it, so that the student does not have to enter it (source: answer "User, chat 2026-12-30")
- Q30 [Decided] The teacher can lock single students by hand, not only all seats at once (source: answer "User, chat 2026-12-30")
- Q31 [Decided] The teacher confirms before two students swap seats (source: answer "User, chat 2026-12-30")
- Q32 [Decided] Deleted charts are not shown in the list of charts. They are out of sight, so that a teacher restores one only on purpose and never by an accidental click (source: answer "User, chat 2026-12-30")
- [Delegated] Other server technology, how codes are stored and checked, how student pages learn that a turn has opened, and the exact look of the student screen and slips, within the rules above
