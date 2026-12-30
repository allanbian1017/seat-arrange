# 0014: The student page is a build of its own

- **Status:** Accepted, 2026-12-24. A code in the address only going to the box is superseded by [0041](0041-own-link-enters-the-code.md)
- **Decided by:** The plan ("built separately, with no teacher code in it"). How, and what is shared, by Claude while building it

## Context

Students open the page on their own phones, often on mobile data. It needs only a small part of what teachers use, and it must keep a code out of the browser's storage and address (R64, R65). The device's clock may be wrong or changed on purpose (R68).

## Decision

- Vite runs twice. The second run, `--mode student`, puts `student.html` with one script and one style sheet in the same `dist`. A test checks that the script names no teacher address and loads nothing else.
- The two builds share source files: seat order, arrow keys, wording, times, and requests to the server.
- The code is held only in the page's memory. A code in the address (`#…`) is moved to the box at once. A page the browser brings back from memory is cleared.
- The time left counts from the server's last answer with `performance.now()`, which a changed device clock does not affect.
- The page stops asking the server once its code is refused, so that an old open page does not use up the five wrong codes of a shared computer (R41).

## Other options

- **One build with several pages.** Simpler, but the bundler then shares files between pages, and teacher code can end up in one that students load.
- **A page without React.** Smaller, but it would need its own versions of the language switch, polling and seat drawing.

## Consequences

- React is downloaded twice by someone who uses both sides.
- The wording file is shared, so the student script also holds the teachers' button texts. They are not secret, and cost a few kilobytes.
- `npm run build:web` empties `dist` first and then runs both builds. Running `vite build` alone makes only the teacher's half.
