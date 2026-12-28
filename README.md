# Seating chart

Teachers have nothing to install; the class list and seating stay in their browser. It holds one class at a time. The site is moving to a server with accounts and student seat choice, in the steps of [the plan](docs/student-seat-choice-plan.md).

- **Language:** Traditional Chinese by default, with a button to switch to English. The PDF uses the language on screen.
- **Class list:** import Excel (`.xlsx`, `.xls`) or CSV, or paste from a spreadsheet. Number and name columns are detected, with English or Chinese headings.
- **Layout:** starts at 7 columns × 6 rows with the front of the room at the bottom. Any size up to 12 × 12. The last settings used are remembered.
- **Arrange:** drag a student to a seat, or select a student and then a seat. Dropping on a taken seat swaps the two. You can also seat by number or shuffle.
- **Download PDF:** one A4 landscape page, drawn the way the room is shown on screen.

Columns are numbered from the teacher's left, so "seat by number" starts at the bottom left with the front at the bottom.

## Putting it online

Run `npm run build`. It makes `dist`, which holds only the files the site needs. Copy that folder to any web server. For an update, run it again and replace the folder. The site no longer works when opened by double-click.

Use a separate `https` address, such as a subdomain. Class lists are saved in each teacher's browser, and other pages at the same address could read them. If the address changes later, saved charts do not follow.

## Changing the code

The site is written in TypeScript with React and needs Node 24 or later to build. Run `npm install` and `npx playwright install chromium` (the browser for the tests) once, then:

- `npm run build` checks the types and remakes `dist`
- `npm test` runs all the tests
- `npm run lint` looks for likely mistakes in the code, and `npm run check` checks the types
- `make -C server lint` does both for the server, and checks its style. The first run builds the linter, which takes about half a minute. `make -C server` lists the other commands of the server, which needs no Node

Edit the files in `src`, never the ones in `dist`, which each build replaces.

- `src/i18n.ts`: all wording, in both languages
- `src/core.ts`: list parsing and seating rules
- `src/sheet.ts`: the printed page and PDF
- `src/teacher/`, `src/language.tsx`, `src/index.html`, `src/style.css`: the page itself
- `vite.config.ts`: how `dist` is built
- `tests/`: the tests, described below
- `docs/`: the approved spec
- `package.json`, `package-lock.json`: the packages used and their exact versions

### Tests

| Command | Where | What it covers |
|---|---|---|
| `npm run test:unit` | `tests/unit` | list parsing, seating rules, wording and PDF structure, without a browser |
| `make -C server test` | `server` | each layer by itself, then sign-in, saving and deletion on a local test database; needs Go and Java 21 or later |
| `npm run test:page` | `tests/page` | the page itself: first visit, languages, screen sizes, accessibility, printing |
| `npm run test:e2e` | `tests/e2e` | what teachers do: import, drag, swap, undo, resize, download |
| `npm run test:smoke` | tests tagged `@smoke` | the few browser tests that run before each commit |
| `npm run test:coverage` | all of the above | runs every test and shows how much of the website and the server they use; `coverage/index.html` shows the website line by line |

The browser tests use Chromium on a fresh build in `.test-site`, so they never change `dist`.

Each `git commit` first runs lint, the type check, the unit and server tests and the smoke tests, and stops if any fail. Commits that only touch `docs` or `.md` files skip this. To add a browser test to the commit checks, tag it `{ tag: '@smoke' }`. The checks read the files as they are on disk, including changes you have not staged. `git commit --no-verify` skips them in an emergency.

GitHub runs everything again on each pull request and each push to `main` (`.github/workflows/ci.yml`). When a browser test fails there, the run's `playwright-traces` download shows what happened, step by step.

When all tests pass, the Actions run summary shows how much of the code they run: unit, server and browser tests together, with files that no test loads at 0%. On same-repository pull requests, CI also creates or updates a comment with it when it has permission to post.

Git holds only the source. `node_modules` and `dist` are ignored, because `npm install` and `npm run build` recreate them. The Excel reader (SheetJS) comes from the publisher's own site, `cdn.sheetjs.com`, which is where it releases current versions.
