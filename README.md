# Seating chart

A website for a school. Teachers sign in with Google, arrange their classes and download the seating chart as a PDF. They can also let chosen students pick their own seats, one after another, on a phone or a computer.

It is not online yet. [docs/google-cloud.md](docs/google-cloud.md) explains how to put it there.

- **Language:** Traditional Chinese by default, with a button to switch to English. The PDF uses the language on screen.
- **Class list:** import Excel (`.xlsx`, `.xls`) or CSV, or paste from a spreadsheet. Number and name columns are detected, with English or Chinese headings.
- **Layout:** starts at 7 columns × 6 rows with the front of the room at the bottom. Any size up to 12 × 12.
- **Arrange:** drag a student to a seat, or select a student and then a seat. Dropping on a taken seat swaps the two. You can also seat by number or shuffle, or lock all seats.
- **Save:** a chart is saved only with the save button. An old copy on another computer cannot overwrite a newer one.
- **Student turns:** choose students and their order, an opening time, a closing time and a limit for each student. Every student gets a printed slip with a link, a private code and their period. They choose one free seat, and see no names. Whoever misses their period gets one more, after the last student. Chosen seats are locked.
- **Download PDF:** one A4 landscape page, drawn the way the room is shown on screen.

Columns are numbered from the teacher's left, so "seat by number" starts at the bottom left with the front at the bottom.

## How it is built

The website is written in TypeScript with React. It is only files, which Cloudflare serves. A server written in Go keeps the data in Firestore, Google's database, and runs on one small Google machine behind Cloudflare. The [plan](docs/student-seat-choice-plan.md) describes all of it, and the [decision records](docs/adr/README.md) say why.

## Changing the code

You need Node 24 or later, Go, and Java 21 or later for the local test database. Run `npm install` and `npx playwright install chromium webkit` (the browsers for the tests) once, then:

- `npm run dev` runs the whole site on this computer: the website at `http://localhost:5173`, the server at `http://localhost:8080`, and an empty test database. Sign in as `admin@school.example`
- `npm run build` checks the types and remakes `dist`. `VITE_API_ORIGIN` says which server the pages use
- `npm test` runs all the tests
- `npm run deploy` puts the server and the website online; see [docs/google-cloud.md](docs/google-cloud.md)
- `npm run lint` looks for likely mistakes in the code, and `npm run check` checks the types
- `make -C server lint` does both for the server, and checks its style. The first run builds the linter, which takes a minute or two. `make -C server` lists the other commands of the server, which needs no Node

Edit the files in `src`, never the ones in `dist`, which each build replaces.

- `src/i18n.ts`: all wording, in both languages
- `src/core.ts`: list parsing and seating rules
- `src/sheet.ts`: the printed page and PDF
- `server/`: the Go server, [divided into layers](docs/server-packages.md). It has no pages; the website is only files, [at an address of its own](docs/adr/0025-website-and-api-apart.md). `server/domain/turns/` holds the rules of student turns
- `src/teacher/`, `src/student/`, `src/signin/`, `src/language.tsx`, `src/index.html`, `src/sign-in.html`, `src/student.html`, `src/style.css`: the page itself
- `src/_headers`, `src/_redirects`: what browsers may do on each page, and which page an address shows. Cloudflare reads them
- `vite.config.ts`: how `dist` is built
- `tests/`: the tests, described below
- `deploy/`: the scripts and Terraform files for Google Cloud and Cloudflare
- `docs/`: the approved specs, the plan, the decision records and the hosting guide
- `package.json`, `package-lock.json`: the packages used and their exact versions

### Tests

| Command | Where | What it covers |
|---|---|---|
| `npm run test:unit` | `tests/unit` | list parsing, seating rules, wording, PDF structure and changing versions on the machine, without a browser |
| `make -C server test` | `server` | each layer by itself, then sign-in, saving, deletion and student turns on a local test database; needs Go and Java 21 or later |
| `npm run test:page` | `tests/page` | the page itself: first visit, languages, screen sizes, accessibility, printing |
| `npm run test:e2e` | `tests/e2e` | what teachers do: import, drag, swap, undo, resize, download |
| `npm run test:student` | `tests/student` | the student page at phone, tablet and computer size, in Chromium and in WebKit, the engine iPhones use |
| `npm run test:smoke` | tests tagged `@smoke` | the few browser tests that run before each commit |
| `npm run test:coverage` | all of the above | runs every test and shows how much of the website and the server they use; `coverage/index.html` shows the website line by line |

The browser tests run on a fresh build in `.test-site`, with the real server and a local test database, so they never change `dist`.

Each `git commit` first runs lint, the type check, the unit and server tests and the smoke tests, and stops if any fail. Commits that only touch `docs` or `.md` files skip this. To add a browser test to the commit checks, tag it `{ tag: '@smoke' }`. The checks read the files as they are on disk, including changes you have not staged. `git commit --no-verify` skips them in an emergency.

GitHub runs everything again on each pull request and each push to `main` (`.github/workflows/ci.yml`). When a browser test fails there, the run's `playwright-traces` download shows what happened, step by step.

When all tests pass, the Actions run summary shows how much of the code they run: unit, server and browser tests together, with files that no test loads at 0%. On same-repository pull requests, CI also creates or updates a comment with it when it has permission to post.

Git holds only the source. `node_modules` and `dist` are ignored, because `npm install` and `npm run build` recreate them. The Excel reader (SheetJS) comes from the publisher's own site, `cdn.sheetjs.com`, which is where it releases current versions.
