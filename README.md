# Seating chart

Teachers sign in with Google to manage their classes, arrange seats, and let selected students pick their own seats in priority order; charts are saved in each teacher's account. Steps 1–6 of [the plan](docs/student-seat-choice-plan.md) (the teacher site, Go server, database, student turns, and student page) are built; deployment to Google Cloud and Cloudflare (step 7) comes next, so the site is not online yet.

- **Accounts and classes:** teachers sign in with Google using an email on the allowed list, which an admin manages at `/admin`. Each teacher can keep multiple charts; deleted charts stay in a closed section and can be restored.
- **Language:** Traditional Chinese by default, with a button to switch to English. The printed page and PDF use the language on screen.
- **Class list:** import Excel (`.xlsx`, `.xls`) or CSV, or paste from a spreadsheet (number and name columns are detected with English or Chinese headings). You can also add individual students, delete students, or clear the list.
- **Layout:** starts at 7 columns × 6 rows with the front of the room at the bottom (and can be flipped to the top). Any size up to 12 × 12.
- **Arrange:** drag a student to a seat, or select a student and then a seat. Moving onto a taken seat swaps the two, after a question. You can also seat by number, shuffle, clear seats, undo/redo, lock individual students, or lock all seats.
- **Student turns:** choose selected students in priority order, set opening and closing times and a per-student time limit (1 minute to 7 days), and print slips with personal QR codes or copy personal links and codes. Students open their link (or enter their code on `/c/{link}`) on a phone, tablet, or computer to pick an empty seat during their period, without seeing other students' names. Teachers can track progress, cancel a pick, extend the closing time, or end turns early.
- **Save:** a chart is saved only with the save button. An older copy on another computer cannot overwrite a newer one.
- **Print and PDF:** print or download one A4 landscape page, drawn the way the room is shown on screen.

Columns are numbered from the teacher's left, so "seat by number" starts at the bottom left with the front at the bottom.

## Trying it with Docker

To only try the site, you need Docker and nothing else. In this folder, run:

```sh
docker compose up --build
```

The first start takes a few minutes. Then open `http://localhost:5173` and sign in as `admin@school.example`. To play a student, start student turns, press "Copy link" (複製連結) next to a student, and open that link in a private window. Ctrl+C stops everything.

It uses the same ports as `npm run dev`, so only one of them can run at a time. The database is empty at every start too, and other devices cannot open the site, because here anyone can sign in as anyone. After changing the code, run the command again. [Why it works this way](docs/adr/0040-docker-compose-for-trying-the-site.md)

## Changing the code

The website is written in TypeScript with React and needs Node 24 or later to build. The server is written in Go 1.27 (older Go versions fetch it automatically) and uses a local Firestore emulator that needs Java 21 or later. Run `npm install` and `npx playwright install chromium webkit` (the browsers for the tests) once, then:

- `npm run dev` runs the whole site on this computer: the website at `http://localhost:5173`, the server at `http://localhost:8080`, and an empty local test database. Sign in as `admin@school.example` (or add teachers on `/admin`). Override ports with `WEB_PORT` and `API_PORT`
- `npm run build` checks the types and remakes `dist/` (both the teacher/sign-in site and the standalone student page). `VITE_API_ORIGIN` says which server the pages use
- `npm test` runs all unit, server, and browser tests
- `npm run lint` checks the website with Biome (`--error-on-warnings`), and `npm run check` checks TypeScript types
- `make -C server lint` checks the server's style and custom rules (`make -C server format` fixes layout). The first run builds the linter, which takes a minute or two. `make -C server` lists all server commands, which need no Node

Edit the files in `src/`, never the ones in `dist/` or `.test-site/`, which each build replaces.

- `src/i18n.ts`: all wording, in both languages
- `src/core.ts`: list parsing and seating rules
- `src/sheet.ts`: the printed page and PDF
- `src/api.ts`, `src/code.ts`, `src/time.ts`, `src/poll.ts`, `src/arrows.ts`: server requests, student codes, times, polling, and shared chart navigation
- `src/teacher/`: teacher screens in React, including `turns/` for student turns and printed slips
- `src/student/`: standalone student page, built separately with `--mode student` (imports nothing from `src/teacher/` or `src/signin/`)
- `src/signin/`: sign-in page, the only one that contacts Google
- `src/language.tsx`, `src/index.html`, `src/sign-in.html`, `src/student.html`, `src/style.css`: language state, HTML entry points, and styles
- `src/_headers`, `src/_redirects`: what browsers may do on each page, and which page an address shows, in Cloudflare's format (also read locally by `scripts/hosting.ts`)
- `server/`: the Go server, [divided into layers](docs/server-packages.md). It has no pages; the website is only files, [at an address of its own](docs/adr/0025-website-and-api-apart.md). `server/domain/turns/` holds the rules of student turns, and `server/conventions/` holds custom lint rules
- `scripts/`: local dev runner, Firestore emulator helper, static hosting, coverage report, Docker check (`try-site.ts`), and PR video recorder (`record.ts`)
- `compose.yaml`, `Dockerfile`, `server/Dockerfile`, `database/`: Docker Compose setup for trying the site locally
- `vite.config.ts`: how `dist/` is built
- `tests/`: the tests, described below
- `docs/`: approved [seating chart spec](docs/seating-chart-spec.md), [student seat choice spec](docs/student-seat-choice-spec.md), [implementation plan](docs/student-seat-choice-plan.md), [server package guide](docs/server-packages.md), and [ADRs](docs/adr/README.md)
- `package.json`, `package-lock.json`: the packages used and their exact versions

## Tests

| Command | Where | What it covers |
|---|---|---|
| `npm run test:unit` | `tests/unit` | list parsing, seating rules, wording, PDF structure, and Compose checks, without a browser |
| `make -C server test-quick` | `server` | fast domain, usecase, and handler tests without a database |
| `make -C server test` | `server` | conventions and every server layer, including sign-in, saving, deletion, and student turns on a local test database; needs Go and Java 21 or later |
| `npm run test:page` | `tests/page` | the page itself: first visit, languages, screen sizes, accessibility, printing |
| `npm run test:e2e` | `tests/e2e` | what teachers do: import, drag, swap, undo, resize, locks, turns, download |
| `npm run test:student` | `tests/student` | the student page at phone, tablet, and computer size, in Chromium and in WebKit, the engine iPhones use |
| `npm run test:smoke` | tests tagged `@smoke` | the few browser tests that run before each commit |
| `npm run test:coverage` | all of the above | runs every test and shows how much of the website and the server they use; `coverage/index.html` shows the website line by line |

The browser tests run on a fresh build in `.test-site/`, with the real server and a local test database, so they never change `dist/`.

Each `git commit` first runs lint, the type check, the unit and server tests, and the smoke tests, and stops if any fail (`.husky/pre-commit`). Commits that only touch `docs/` or `.md` files skip this. To add a browser test to the commit checks, tag it `{ tag: '@smoke' }`. The checks read the files as they are on disk, including changes you have not staged. `git commit --no-verify` skips them in an emergency.

GitHub runs everything again on each pull request and each push to `main` (`.github/workflows/ci.yml`), including linting the Dockerfiles with hadolint and testing the Docker Compose stack. When a browser test fails there, the run's `playwright-traces` download shows what happened, step by step.

When all tests pass, the Actions run summary shows how much of the code they run: unit, server, and browser tests together, with files that no test loads at 0%. On same-repository pull requests, CI also creates or updates a comment with it when it has permission to post.

To show a reviewer what changed for teachers or students, run `npm run record -- "name of a browser test"` after pushing. It films the test and puts the videos, and what each one shows, in the description of the branch's pull request. [Why, and when](docs/adr/0044-videos-of-changed-steps.md)

Git holds only the source. `node_modules` and `dist` are ignored, because `npm install` and `npm run build` recreate them. The Excel reader (SheetJS) comes from the publisher's own site, `cdn.sheetjs.com`, which is where it releases current versions.
