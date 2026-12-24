# 0013: QR codes drawn on the teacher's page

- **Status:** Accepted, 2026-12-24
- **Decided by:** Claude, while building the plan, which asks for a personal QR code on each slip (R64)

## Context

Each printed slip has a QR code that opens the student page with a 22-character code filled in. That code is all a student needs to choose, so it must not reach anyone else on the way.

## Decision

The teacher's page draws the QR codes itself, as SVG, with the small npm package `qrcode-generator`. The student's code stands after the `#` of the address, a part that browsers never send to a server.

## Other options

- **A QR image service on the internet.** No package needed, but every student's code would be sent to a stranger.
- **Drawing them on our server.** It works, but adds a package and an address to the server for something only the printed page needs.
- **Writing the QR code ourselves.** Several hundred lines that are easy to get subtly wrong.

## Consequences

- One more package on the website: MIT licensed, with no packages of its own, and used only on the teacher's page.
- Codes leave the server only towards the teacher who owns the round.
- Whoever can see or photograph a slip can use its code. The teacher can cancel the pick and hand out a new one.
