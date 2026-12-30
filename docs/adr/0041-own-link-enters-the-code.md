# 0041: A student's own link enters the code

- **Status:** Accepted, 2026-12-30. Supersedes in [0014](0014-student-page-built-on-its-own.md) that a code in the address only goes to the box
- **Decided by:** The user, in chat (Spec v12, Q29): no spaces in codes, and a way to copy the code or a link that needs none. That the page goes on without a button, and that two buttons replace the copied message, by Claude

## Context

The teacher tried the whole site. Slips showed codes in groups, `D4vUS NSzE7 f7bez 238PSbs`, and the spaces looked like part of the code. Next to each student, "Copy" copied a message of six lines with the period, a link and the code, but nothing said that this link was special. Whoever opened it saw the code in the box, and still had to press "Go on".

## Decision

- Codes are shown as they are, without spaces. The page still ignores spaces in what a student types or pastes (R63).
- Next to each student, "Copy link" copies their own link, `/c/{link}#{code}`, and "Copy code" copies only the code. A line above the list says what the link is for.
- Opening that link, or scanning the QR code that holds it, enters the code at once. The page takes it out of the address first, as before.
- If that does not work, for example without a connection, the code is in the box and the student presses "Go on".

## Other options

- **Keeping the message as a third button.** It tells the period before the link is opened, but the page tells it too, and a time in an old message can be wrong after a cancelled pick. Four buttons for each student are also too many.
- **Only filling in the code, as before.** One more press, for no gain: entering a code changes nothing, and choosing a seat still has to be confirmed.
- **The code in the path, `/c/{link}/{code}`.** It looks simpler, but browsers send the path to Cloudflare and the server, where it can end up in a log.
- **Hyphens instead of spaces.** Still something to wonder about, and a double click would then select only a part.

## Consequences

- Whoever gets a student's own link can choose for them, as with the code. The teacher can cancel the pick, and the student gets a new code and link (R6).
- The class link and a student's own link look alike. A teacher who sends one student's link to the whole class gives that student's turn away. The line above the list says to give it only to that student.
- 22 characters without groups are harder to copy by eye. The link and the QR code are the usual ways, and typing the code is the last one.
- An old link counts as a wrong code each time it is opened, so opening it five times in a row makes that browser wait 30 seconds (R41).
