# AGENTS.md

Instructions for AI coding agents working in this repository.

## Recording Decisions (ADRs)

Use the `$architecture-decision-records` skill to record **all** architectural, technical, and design decisions made in this repository.

- Store ADRs under `docs/adr/` using the next sequential number and kebab-case filenames (`docs/adr/NNNN-short-title.md`), matching the existing ADR headings and keeping the table in `docs/adr/README.md` up to date.
- Before implementing a change that introduces a new pattern, technology, data model, API/storage contract, security choice, or meaningful trade-off, check existing ADRs in `docs/adr/README.md` and create a new ADR following the `$architecture-decision-records` skill.
- Never silently rewrite an `Accepted` ADR. When a decision changes, write a new ADR that supersedes the previous one, mark the old one `Superseded by` it, and update `docs/adr/README.md`.
- Record context, `Decided by`, considered/rejected options, rationale, and honest trade-offs/consequences.

## Repository Layout

- `src/core.ts` — Pure class-list parsing and seating rules. Keep it free of DOM access so it stays runnable under Node unit tests.
- `src/i18n.ts` — All user-facing strings in Traditional Chinese (default) and English. Keep Chinese terminology consistent (`學號` for student number, `直排` for columns, `橫排` for rows).
- `src/sheet.ts` — A4 landscape canvas rendering and PDF generation.
- `src/language.tsx` — The language in use. Components take wording from `useWords()`: `T.key`, or `{...t('key')}` for an element holding only that text.
- `src/teacher/` — The teacher's screens in React. `useChart.ts` holds the chart being edited, with undo and selection; `useSaving.ts` keeps it together with the server; `turns/` is the teacher's side of student turns and the printed slips.
- `src/signin/` — The sign-in page, the only one that contacts Google.
- `src/student/` — The page behind a class link, built on its own with `--mode student`. Import nothing from `src/teacher/` or `src/signin/` here. `src/arrows.ts` is shared by both charts.
- `src/code.ts`, `src/time.ts`, `src/poll.ts` — Student codes, times and asking for news. Times from the server are in seconds.
- `src/api.ts` — Every request to the server, and the types it answers with. The server has an address of its own, which the build writes into each page (`VITE_API_ORIGIN`).
- `src/index.html`, `src/sign-in.html`, `src/student.html`, `src/style.css` — The page itself and its look.
- `src/_headers`, `src/_redirects` — Which page belongs to which address, and what browsers may do there, in Cloudflare's format. `scripts/hosting.ts` follows the same rules on this computer.
- `vite.config.ts` — Builds `src/` into `dist/` (or `.test-site/` for the browser tests). Never edit generated output in either.
- `server/` — The Go server. It answers with JSON and has no pages; the website has an address of its own (ADR 0025). In layers: `domain/` has one file for each topic, with its data and its use case interface. `usecase/` (business logic) implements them, and `handler/` (HTTP, with Gin) uses them. `repo/` (Firestore) and `service/` (other companies' services) each define an interface and implement it, for `usecase/`. `domain/turns/` holds the rules of turns, with no clock or database. `main.go` connects them. `mocks/` is generated from the interfaces by `npm run mocks`; never edit it. Read `docs/server-packages.md` before adding server code; `packages_test.go` checks the imports.
- `scripts/firestore.ts` — Starts the local test database, then runs a command with it. `scripts/dev.ts` (`npm run dev`) runs the website and the server next to each other.
- `scripts/coverage.ts` — How much of `src/` and `server/` all tests together run. In a browser test, open extra browsers with `someoneElse()`, or what they run is not counted.
- `deploy/` — Scripts for Google Cloud and Cloudflare: `terraform/` describes everything for the server, `setup.sh` applies it and prepares the machine, `deploy.sh` puts each version online (the server first, then the website), `release.sh` runs on the machine itself, `wrangler.jsonc` describes the website on Cloudflare. The server must keep working with the website before it. Never run them without being asked; they change the real site. The guide is `docs/google-cloud.md`.
- `docs/` — Approved product specifications (`docs/*-spec.md`), implementation plans (`docs/*-plan.md`), and ADRs (`docs/adr/`).
- `tests/` — Unit (`tests/unit`), page (`tests/page`), end-to-end (`tests/e2e`) and student page (`tests/student`, in Chromium and WebKit at three sizes) suites. `tests/site.ts` gives each browser-test worker its own website, server and database.

## Coding Conventions

- Server: Go 1.27 (older versions fetch it by themselves), with Gin, in the style of [Uber's guide](https://github.com/uber-go/guide/blob/master/style.md). Define the interface and its types first, then implement them. One file for each topic, with the same name in every layer; the name says what the file is for. Test each layer alone: handlers and use cases with mocks, `repo/` on Firestore. In `handler/`, name the types of requests `…Req` and of answers `…Resp`. Make each part with a `New…` function, and keep its fields private. Handlers decide nothing, and use cases know neither HTTP nor Firestore. Use the request's `now`, never the clock. Read JSON with `read`, not Gin's binding. Never log a class link, a code or a name, so leave Gin's logger out.
- Runtime/toolchain: Node 24+, TypeScript (`strict`, `erasableSyntaxOnly`, `verbatimModuleSyntax`, `allowImportingTsExtensions` — include `.ts` extensions on relative imports).
- Keep all UI wording in `src/i18n.ts` in both Traditional Chinese and English.
- Consult `docs/` specs before changing user-facing behavior.
- Follow Biome lint rules in `biome.json` (`npm run lint` treats warnings as errors).

## Verification

Run relevant checks before finishing a change:

- `npm run lint` — Biome linter (`--error-on-warnings`)
- `npm run check` — TypeScript type check (`tsc`)
- `npm run build` — Type check + build `dist/`
- `npm run test:unit` — Fast Node unit tests (`tests/unit/*.test.ts`)
- `npm run lint:server` — golangci-lint, set up in `server/.golangci.yml`. `npm run format:server` fixes the layout
- `npm run lint:deploy` — Checks `deploy/`: shellcheck, and Terraform's format, validation and tests. Needs both programs, but no Google account
- `npm run test:server` — Go tests on a local Firestore. Needs Java 21+; the first run downloads the emulator
- `npm run test:smoke` — Playwright `@smoke` browser tests
- `npm run test:coverage` — Runs all tests while recording what they use, then writes `coverage/summary.md`
- `npm test` — Full unit + server + Playwright test suite

Note: `.husky/pre-commit` runs `lint`, `lint:server`, `check`, `test:unit`, `test:server`, and `test:smoke` automatically for any commit touching non-doc files (commits touching only `docs/` or `*.md` skip it).
