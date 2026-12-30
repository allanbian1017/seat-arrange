# Seating chart

Teachers sign in with Google and arrange their classes; charts are saved in their account. The site is being built in the steps of [the plan](docs/student-seat-choice-plan.md): students choosing their own seats come next, and it is not online yet.

- **Language:** Traditional Chinese by default, with a button to switch to English. The PDF uses the language on screen.
- **Class list:** import Excel (`.xlsx`, `.xls`) or CSV, or paste from a spreadsheet. Number and name columns are detected, with English or Chinese headings.
- **Layout:** starts at 7 columns × 6 rows with the front of the room at the bottom. Any size up to 12 × 12.
- **Arrange:** drag a student to a seat, or select a student and then a seat. Dropping on a taken seat swaps the two, after a question. You can also seat by number or shuffle, or lock all seats.
- **Save:** a chart is saved only with the save button. An old copy on another computer cannot overwrite a newer one.
- **Download PDF:** one A4 landscape page, drawn the way the room is shown on screen.

Columns are numbered from the teacher's left, so "seat by number" starts at the bottom left with the front at the bottom.

## Changing the code

The site is written in TypeScript with React and needs Node 24 or later to build. Run `npm install` and `npx playwright install chromium webkit` (the browsers for the tests) once, then:

- `npm run dev` runs the whole site on this computer: the website at `http://localhost:5173`, the server at `http://localhost:8080`, and an empty test database. It needs Go and Java too
- `npm run build` checks the types and remakes `dist`. `VITE_API_ORIGIN` says which server the pages use
- `npm test` runs all the tests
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
- `docs/`: the approved spec
- `package.json`, `package-lock.json`: the packages used and their exact versions

### Trying it with Docker

To only try the site, you need Docker and nothing else. In this folder, run:

```sh
docker compose up --build
```

The first start takes a few minutes. Then open `http://localhost:5173` and sign in as `admin@school.example`. To play a student, start student turns, press "Copy link" (複製連結) next to a student, and open that link in a private window. Ctrl+C stops everything.

It uses the same ports as `npm run dev`, so only one of them can run at a time. The database is empty at every start too, and other devices cannot open the site, because here anyone can sign in as anyone. After changing the code, run the command again. [Why it works this way](docs/adr/0040-docker-compose-for-trying-the-site.md)

### Tests

| Command | Where | What it covers |
|---|---|---|
| `npm run test:unit` | `tests/unit` | list parsing, seating rules, wording and PDF structure, without a browser |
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

To show a reviewer what changed for teachers or students, run `npm run record -- "name of a browser test"` after pushing. It films the test and puts the videos, and what each one shows, in the description of the branch's pull request. [Why, and when](docs/adr/0044-videos-of-changed-steps.md)

Git holds only the source. `node_modules` and `dist` are ignored, because `npm install` and `npm run build` recreate them. The Excel reader (SheetJS) comes from the publisher's own site, `cdn.sheetjs.com`, which is where it releases current versions.
