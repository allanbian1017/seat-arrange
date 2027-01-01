# AGENTS.md

Instructions for AI coding agents working in this repository.

## Recording Decisions (ADRs)

Use the `$architecture-decision-records` skill to record **all** architectural, technical, and design decisions made in this repository.

- Store ADRs under `docs/adr/` using the next sequential number and kebab-case filenames (`docs/adr/NNNN-short-title.md`), matching the existing ADR headings and keeping the table in `docs/adr/README.md` up to date.
- Before implementing a change that introduces a new pattern, technology, data model, API/storage contract, security choice, or meaningful trade-off, check existing ADRs in `docs/adr/README.md` and create a new ADR following the `$architecture-decision-records` skill.
- Never silently rewrite an `Accepted` ADR. When a decision changes, write a new ADR that supersedes the previous one, mark the old one `Superseded by` it, and update `docs/adr/README.md`.
- Record context, `Decided by`, considered/rejected options, rationale, and honest trade-offs/consequences.

## Review Comments Become Checks

Do your best to turn every comment on a pull request into a deterministic check, so that nobody has to make the same comment twice (ADR 0035).

- Fix what the comment is about, everywhere it occurs. Then add the check in the same pull request.
- Use the first of these that can find the mistake:
  1. A setting of a linter we already have: `server/.golangci.yml`, `biome.json`, or the compiler options in `tsconfig.json`.
  2. A rule of our own: for the server in `server/conventions/rules.go`, with samples of the mistake and of the right way in `rules_test.go`. For TypeScript, a `biome-….grit` file named in `plugins` of `biome.json`, such as `biome-file-paths.grit`.
  3. A test, for what the program does and not how it is written.
- Show that the check fails on the code that got the comment, and passes once it is fixed. Its message says what to write instead.
- If no program can decide it, such as whether a name is clear, do not force a rule. Say so in the reply to the comment, and write the convention down here or in `docs/`.

Conventions no program can check:

- When a rule in a spec or an ADR changes, search all of `docs/` and `README.md` for sentences about the old behavior, and correct them in the same pull request. Accepted ADRs stay as they are.

## Repository Layout

- `src/core.ts` — Pure class-list parsing and seating rules. Keep it free of DOM access so it stays runnable under Node unit tests.
- `src/i18n.ts` — All user-facing strings in Traditional Chinese (default) and English. Keep Chinese terminology consistent (`學號` for student number, `直排` for columns, `橫排` for rows).
- `src/sheet.ts` — A4 landscape canvas rendering and PDF generation.
- `src/language.tsx` — The language in use. Components take wording from `useWords()`: `T.key`, or `{...t('key')}` for an element holding only that text.
- `src/teacher/` — The teacher's screens in React. `useChart.ts` holds the chart being edited, with undo and selection; `useSaving.ts` keeps it together with the server; `turns/` is the teacher's side of student turns and the printed slips.
- `src/signin/` — The sign-in page, the only one that contacts Google.
- `src/student/` — The page behind a class link, built on its own with `--mode student`. Import nothing from `src/teacher/` or `src/signin/` here; the linter refuses it. `src/arrows.ts` is shared by both charts.
- `src/code.ts`, `src/time.ts`, `src/poll.ts` — Student codes, times and asking for news. Times from the server are in seconds.
- `src/api.ts` — Every request to the server, and the types it answers with. The server has an address of its own, which the build writes into each page (`VITE_API_ORIGIN`).
- `src/index.html`, `src/sign-in.html`, `src/student.html`, `src/style.css` — The page itself and its look.
- `src/_headers`, `src/_redirects` — Which page belongs to which address, and what browsers may do there, in Cloudflare's format. `scripts/hosting.ts` follows the same rules on this computer.
- `vite.config.ts` — Builds `src/` into `dist/` (or `.test-site/` for the browser tests). Never edit generated output in either.
- `server/` — The Go server. It answers with JSON and has no pages; the website has an address of its own (ADR 0025). In layers: `domain/` has one file for each topic, with its data and its use case interface. `usecase/` (business logic) implements them, and `handler/` (HTTP, with Gin) uses them. `repo/` (Firestore) and `service/` (other companies' services) each define an interface and implement it, for `usecase/`. `domain/turns/` holds the rules of turns, with no clock or database. `main.go` connects them. `mocks/` is generated from the interfaces by `make mocks`; never edit it. The `Makefile` has every command for the server. `handler/dev_sign_in.go` is only in a program built with `-tags dev`, never in the one on the real site (ADR 0029). Read `docs/server-packages.md` before adding server code; `packages_test.go` checks the imports. `conventions/` is a linter of our own for what earlier reviews found, run by `make lint`; when a review finds something a program could have found, add a rule there (ADR 0035).
- `scripts/firestore.ts` — Starts the local test database for the browser tests and `npm run dev`. `server/firestore.sh` holds its version, and starts it for the Go tests. `scripts/dev.ts` (`npm run dev`) runs the website and the server next to each other.
- `compose.yaml` — The whole site on this computer with only Docker, for trying it out and never for the real site (ADR 0040). `scripts/try-site.ts` checks that it works. Each part has its `Dockerfile` in its own folder: `database/`, `server/`, and the top folder for the website. What the website's copies has to be named in `.dockerignore`. Follow [Docker's guide](https://docs.docker.com/build/building/best-practices/); GitHub checks them with hadolint.
- `scripts/record.ts` — Films browser tests and puts the videos in the pull request (`npm run record`, ADR 0044).
- `scripts/coverage.ts` — How much of `src/` and `server/` all tests together run. It fails if they run nothing of a file. In a browser test, open extra browsers with `someoneElse()`, or what they run is not counted.
- `deploy/` — Scripts for Google Cloud and Cloudflare: `terraform/` describes everything for the server, `setup.sh` applies it and prepares the machine, `deploy.sh` puts each version online (the server first, then the website), `release.sh` runs on the machine itself, `remove.sh` deletes everything for good and is the only one that may delete the database (ADR 0050), `wrangler.jsonc` describes the website on Cloudflare. The server must keep working with the website before it. Never run them without being asked; they change the real site. The guide is `docs/infra-setup-guide.md`.
- `docs/` — Approved product specifications (`docs/*-spec.md`), implementation plans (`docs/*-plan.md`), and ADRs (`docs/adr/`).
- `tests/` — Unit (`tests/unit`), page (`tests/page`), end-to-end (`tests/e2e`) and student page (`tests/student`, in Chromium and WebKit at three sizes) suites. `tests/site.ts` gives each browser-test worker its own website, server and database.

## Coding Conventions

- Server: Go 1.27 (older versions fetch it by themselves), with Gin, in the style of [Uber's guide](https://github.com/uber-go/guide/blob/master/style.md). Define the interface and its types first, then implement them. One file for each topic, with the same name in every layer; the name says what the file is for. Choose tests by what they prove (ADR 0043): fast ones with mocks for rules, refusals and answers in `usecase/` and `handler/`, and `repo/` on Firestore. Write several cases as a table, each with a name. In `handler/`, name the types of requests `…Req` and of answers `…Resp`. Make each part with a `New…` function, and keep its fields private. Handlers decide nothing, and use cases know neither HTTP nor Firestore. A fixed set of values is an enum with `String()`, and with `Parse…` if it is stored; the database and the pages get the word (ADR 0032). Types in `domain/` have no `firestore` tags: `repo/` has a `…Model` for each document (ADR 0034). Deleting only marks a record; never erase one (ADR 0030). Use cases ask the clock they were made with, once, and take no time as input (ADR 0028). Read JSON with `read`, not Gin's binding. Never log a class link, a code or a name, so leave Gin's logger out.
- Runtime/toolchain: Node 24+, TypeScript (`strict`, `erasableSyntaxOnly`, `verbatimModuleSyntax`, `allowImportingTsExtensions` — include `.ts` extensions on relative imports).
- TypeScript has a first style baseline in `biome.json`, inspired by [Google's TypeScript Style Guide](https://google.github.io/styleguide/tsguide.html) (ADR 0051). Add a rule when a defect, a recurring review comment or an agreed convention justifies it; a rule of the guide that is missing is no defect by itself.
- Keep all UI wording in `src/i18n.ts` in both Traditional Chinese and English.
- Consult `docs/` specs before changing user-facing behavior.
- Follow Biome lint rules in `biome.json` (`npm run lint` treats warnings as errors).

## Verification

Run relevant checks before finishing a change:

- `npm run lint` — Biome linter (`--error-on-warnings`)
- `npm run check` — TypeScript type check (`tsc`)
- `npm run build` — Type check + build `dist/`
- `npm run test:unit` — Fast Node unit tests (`tests/unit/*.test.ts`)
- `make -C server lint` — golangci-lint with our own rules, set up in `server/.golangci.yml`. `make -C server format` fixes the layout
- `npm run lint:deploy` — Checks `deploy/`: shellcheck, and Terraform's format, validation and tests. Needs both programs, but no Google account
- `make -C server test` — Go tests on a local Firestore. Needs Java 21+; the first run downloads the emulator
- `npm run test:smoke` — Playwright `@smoke` browser tests
- `npm run test:coverage` — Runs all tests while recording what they use, then writes `coverage/summary.md`
- `npm test` — Full unit + server + Playwright test suite

Note: `.husky/pre-commit` runs `lint`, `check`, `test:unit`, `test:smoke`, and the server's `lint` and `test` automatically for any commit touching non-doc files (commits touching only `docs/` or `*.md` skip these). Every commit is checked for private files, keys and tokens, and for commands in the guides that do not exist.

### Choosing tests (ADR 0043)

- Write the simplest reliable check that proves the behavior, and name the mistake it would catch. Rules, refusals and answers get a fast test; the database is tested on Firestore, and the most important journeys in the browser. A handler that only passes a request on needs no test of its own.
- Remove a test only if another one would catch the same mistake.
- Read the coverage report for changed code where a mistake would do harm. Do not add tests only to raise a number, or leave files out of the report. A missing check of important behavior blocks the merge.

### Videos and screenshots (ADR 0044, 0049)

- A pull request that visibly changes a page, or what it prints, shows it in its description. "N/A" and why only when nothing visible changes, such as documents, scripts or the inside of the server.
- When a teacher or student does something different, or gets a different result: a video. After each push, run `npm run record -- "name of the browser test that shows it"`. It puts the newest videos in the description, and needs the GitHub CLI 2.99 or newer.
- The test says what each video shows, for a reviewer who does not know the code: `shows(page, 'Student 1 confirms a seat')` before each part, with the page of the person who does it. The command refuses a video without this.
- If no browser test shows the change, write one in the same pull request. In a browser test that needs more time, use `test.slow()`.
- A change of only look, such as wording, color, size or spacing: screenshots, before and after, with the same browser and window size, also when the pull request has videos of something else. A new page or part has no "before". What a video already shows needs none.
- Above each screenshot, one line: what it shows and the commit it was made from. After a push, make them again if the look changed since; if not, add that it is the same at the new commit.
- Upload them into the description, above the recording lines, never into Git. From the top folder: put them in `recordings/` (`mkdir -p recordings`, after any `npm run record`, which empties it), save the description just before uploading with `gh pr view --json body -q .body > recordings/description.md`, add `![what it shows](recordings/before.png)` and so on to it, then run `gh pr edit --body-file recordings/description.md --attach recordings/before.png --attach recordings/after.png`, which replaces the whole description. With no "before", leave out `before.png` and its `--attach`. Without the right to push, drag the pictures into the description in the browser.
- They show made-up people only, from the data of the tests or a local page, and no real domain, address, project or client ID: the repository is public.
- If the videos or screenshots cannot be made, say why and leave the pull request a draft.
