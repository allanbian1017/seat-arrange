# 0001: Go server and React website

- **Status:** Accepted, 2026-12-24. The part about `net/http` superseded by [0020](0020-gin-and-layered-packages.md)
- **Decided by:** the user, in chat (Spec v8, Q26)

## Context

Today the site is one page in plain TypeScript with no server. Student turns need a server that checks codes, order and time, and the website gains several new screens.

## Decision

The server is written in Go, using the standard `net/http` for its addresses. The website is written in React with TypeScript and built with Vite.

## Other options

- **Node and TypeScript for the server.** The first version of the plan proposed this, because the page and the server could share the seating and turn rules.
- **Keeping the page in plain TypeScript.** No rewrite, but every new screen would be built by hand.

## Consequences

- The server is one small program that suits a small machine ([0003](0003-one-free-tier-machine.md)).
- Two languages cannot share code, so each rule lives in one place. The website does class lists, seating and the PDF. The server alone decides turns, times and codes, and the page asks it for the periods.
- `src/app.ts` is rewritten. `core.ts`, `i18n.ts` and `sheet.ts` stay. The existing browser tests check that nothing changed for teachers.
- The version that opens from a folder ends with the move to React.
- Working on the project now needs Go as well as Node.
