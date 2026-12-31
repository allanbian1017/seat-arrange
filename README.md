# Seating chart

A web app for teachers to manage classroom seating charts and run priority seat selection for selected students.

## Background

Arranging classroom seats is straightforward until selected students need to pick their own seats first. Coordinating turns by hand—handing out time slots, making sure nobody takes another student's turn, keeping classmates' names private on student devices, and seating everyone else afterward without disturbing chosen seats—takes time and easily leads to mistakes.

## How it solves the problem

- **Private teacher accounts:** teachers sign in with Google using an email on an admin-managed allowed list (`/admin`). Each teacher manages multiple classes, and charts are saved in their account with revision checks so an older tab cannot overwrite a newer save.
- **Flexible seating editor:** import a class list from Excel (`.xlsx`, `.xls`), CSV, or a spreadsheet paste (English or Chinese headings detected automatically), or add, edit, and remove students directly. Arrange rooms up to 12 × 12 by dragging, clicking, seating by number, or shuffling, with undo/redo, individual or full-room seat locks, and Traditional Chinese / English switching.
- **Fair, clock-driven student turns:** teachers pick students in priority order, set opening/closing times and a per-student time limit (1 minute to 7 days), and share printed slips with personal QR codes or copy personal links and codes. The server enforces every period from its own clock: if a student misses a turn, they move to the end of the queue for one second chance.
- **Privacy-first student page:** students open their link (or enter their code at `/c/{link}`) on a phone, tablet, or computer. Taken seats show only as taken—never other students' names or numbers—and codes are never saved in the browser so shared computers stay safe.
- **Print-ready output:** once selected students finish (their seats lock automatically), the teacher seats the rest of the class and prints or downloads an A4 landscape PDF matching the on-screen room orientation.

Columns are numbered from the teacher's left, so "seat by number" starts at the bottom left when the front of the room is at the bottom.

## How to use it

### 1. Run it locally with Docker

The fastest way to try the full site needs only Docker:

```sh
docker compose up --build
```

The first start takes a few minutes. Once running, open `http://localhost:5173`. Ctrl+C stops everything.

> It uses the same ports (`5173` and `8080`) as `npm run dev`, starts with an empty database each time, and binds to localhost only because anyone can sign in as anyone in local mode. Rebuild after code changes. [Why it works this way](docs/adr/0040-docker-compose-for-trying-the-site.md)

### 2. Walkthrough

1. **Sign in (Admin / Teacher):** open `http://localhost:5173` and sign in as `admin@school.example` (in local mode). Visit `/admin` to add or remove allowed teacher emails.
2. **Create a class chart:** create a new chart, set the room size (default 7 columns × 6 rows, front at bottom or top), and import or paste a class list—or add students one by one.
3. **Arrange and save:** drag students or click a student then a seat (moving onto a taken seat asks before swapping), lock any pre-assigned seats, and click **Save** (儲存).
4. **Run student turns:** choose students in priority order, set the opening time, closing time, and time limit, then start turns. Print slips with QR codes or click **Copy link** (複製連結) next to a student. While turns run, you can monitor progress, cancel a pick (issuing a new code), extend the closing time, or end turns early.
5. **Choose as a student:** open a copied student link in a private window (or open `/c/{link}` and enter the code). During the student's period, pick an empty seat and confirm.
6. **Finish and export:** after turns end, seat remaining students (chosen seats stay locked) and print or download the A4 landscape PDF.

### 3. Put it online

It is not online yet. [docs/infra-setup-guide.md](docs/infra-setup-guide.md) explains how to put it there. The website is only files, which Cloudflare serves. The server keeps the data in Firestore, Google's database, and runs on one small Google machine behind Cloudflare.

## Changing the code

The website is TypeScript + React (Node 24+). The server is Go 1.27 (older Go versions fetch it automatically) with a local Firestore emulator (Java 21+). Run `npm install` and `npx playwright install chromium webkit` once, then:

- `npm run dev` runs the website (`http://localhost:5173`), server (`http://localhost:8080`), and an empty local Firestore emulator. Sign in as `admin@school.example`. Override ports with `WEB_PORT` and `API_PORT`
- `npm run build` checks types and builds `dist/` (the teacher/sign-in site and the standalone student page). `VITE_API_ORIGIN` sets the server address
- `npm test` runs all unit, server, and browser tests
- `npm run deploy` puts the server and the website online; see [docs/infra-setup-guide.md](docs/infra-setup-guide.md)
- `npm run lint` runs Biome (`--error-on-warnings`), and `npm run check` runs TypeScript type checking
- `make -C server lint` checks the server's style and custom rules (`make -C server format` fixes layout). The first run builds the linter, taking a minute or two. `make -C server` lists all server commands

Edit files in `src/`, never `dist/` or `.test-site/`, which each build replaces.

- `src/i18n.ts`: all wording in Traditional Chinese and English
- `src/core.ts`: class list parsing and seating rules
- `src/sheet.ts`: A4 landscape canvas rendering and PDF generation
- `src/api.ts`, `src/code.ts`, `src/time.ts`, `src/poll.ts`, `src/arrows.ts`: server requests, student codes, times, polling, and shared chart navigation
- `src/teacher/`: teacher screens in React, including `turns/` for student turns and printed slips
- `src/student/`: standalone student page, built separately with `--mode student` (imports nothing from `src/teacher/` or `src/signin/`)
- `src/signin/`: sign-in page, the only page that contacts Google
- `src/language.tsx`, `src/index.html`, `src/sign-in.html`, `src/student.html`, `src/style.css`: language state, HTML entry points, and styles
- `src/_headers`, `src/_redirects`: browser security headers and routes in Cloudflare's format (also read locally by `scripts/hosting.ts`)
- `server/`: Go server, [divided into layers](docs/server-packages.md), with no HTML pages ([at an address of its own](docs/adr/0025-website-and-api-apart.md)). `server/domain/turns/` holds turn rules, and `server/conventions/` holds custom lint rules
- `scripts/`: local dev runner, Firestore emulator helper, static hosting, coverage report, Docker check (`try-site.ts`), and PR video recorder (`record.ts`)
- `compose.yaml`, `Dockerfile`, `server/Dockerfile`, `database/`: Docker Compose setup for trying the site locally
- `deploy/`: the scripts and Terraform files for Google Cloud and Cloudflare
- `vite.config.ts`: Vite build configuration for `dist/` and `.test-site/`
- `tests/`: unit, page, end-to-end, and student test suites
- `docs/`: approved [seating chart spec](docs/seating-chart-spec.md), [student seat choice spec](docs/student-seat-choice-spec.md), [implementation plan](docs/student-seat-choice-plan.md), [server package guide](docs/server-packages.md), [hosting guide](docs/infra-setup-guide.md), and [ADRs](docs/adr/README.md)
- `package.json`, `package-lock.json`: packages and exact versions

## Tests

| Command | Where | What it covers |
|---|---|---|
| `npm run test:unit` | `tests/unit` | list parsing, seating rules, wording, PDF structure, Compose checks, and changing versions on the machine, without a browser |
| `make -C server test-quick` | `server` | fast domain, usecase, and handler tests without a database |
| `make -C server test` | `server` | conventions and every server layer, including sign-in, saving, deletion, and student turns on a local test database; needs Go and Java 21 or later |
| `npm run test:page` | `tests/page` | the page itself: first visit, languages, screen sizes, accessibility, printing |
| `npm run test:e2e` | `tests/e2e` | what teachers do: import, drag, swap, undo, resize, locks, turns, download |
| `npm run test:student` | `tests/student` | the student page at phone, tablet, and computer size, in Chromium and WebKit (the engine iPhones use) |
| `npm run test:smoke` | tests tagged `@smoke` | the subset of browser tests run before each commit |
| `npm run test:coverage` | all of the above | runs every test and reports website + server coverage; `coverage/index.html` shows the website line by line |

Browser tests run against a fresh build in `.test-site/` with the real server and a local test database, leaving `dist/` untouched.

Each `git commit` runs lint, type check, unit and server tests, and smoke tests (`.husky/pre-commit`); commits touching only `docs/` or `*.md` skip these. Every commit is checked for private files, keys and tokens, and for commands in the guides that do not exist. Tag a browser test `{ tag: '@smoke' }` to include it in the smoke tests. `git commit --no-verify` skips commit checks in an emergency.

GitHub Actions (`.github/workflows/ci.yml`) runs all checks on pull requests and pushes to `main`, including hadolint on Dockerfiles and testing the Docker Compose stack. Failed browser tests upload `playwright-traces`, and passing runs publish combined coverage in the summary (and a PR comment on same-repo PRs).

A PR that visibly changes a page shows it. For changed teacher or student flows, run `npm run record -- "name of a browser test"` after pushing ([videos](docs/adr/0044-videos-of-changed-steps.md)); for a changed look that no video shows, add [screenshots](docs/adr/0049-screenshots-of-changed-looks.md).

Git holds only source files (`node_modules` and `dist` are ignored). The Excel reader (SheetJS) is installed from `cdn.sheetjs.com`.
