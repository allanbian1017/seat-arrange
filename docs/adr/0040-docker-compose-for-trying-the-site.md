# 0040: Docker Compose runs the site for trying it out

- **Status:** Accepted, 2026-12-30
- **Decided by:** The user asked for Docker Compose, and approved the plan in chat. A Dockerfile for each part came from their question in the review of the pull request. The details, by Claude

## Context

`npm run dev` runs the whole site on one computer, but needs Node, Go and Java. Someone who only wants to try the site has to install all three first.

## Decision

- `docker compose up --build` runs the test database, the server and the website, each in a container of its own. It needs only Docker.
- Each part has a Dockerfile of its own in `docker/`, named after it. They share nothing, so each can be read and changed alone.
- The server is the one with the sign-in for tests ([0029](0029-test-sign-in-in-a-build-of-its-own.md)), so nobody needs a Google account. Therefore the ports of the website and the server are open to this computer alone, and the database has none. A unit test checks this.
- The website is served by Vite, with the same settings and rules as `npm run dev`. The emulator comes from `server/firestore.sh`, so its version is still in one place.
- GitHub starts everything for each pull request, and `scripts/try-site.ts` then makes a chart as a teacher and opens a turn as a student.
- It is not for the real site, and the images are not published.

## Other options

- **Only `npm run dev`.** Nothing to maintain, but three programs to install. It stays the way to change the code, because it shows changes to the website at once.
- **One container that runs `npm run dev`.** A shorter file, but a large image with all three tools. `scripts/dev.ts` would have to change as well, because its programs would listen only inside the container.
- **One Dockerfile with a section for each part.** One file fewer to open, but it mixes three programs that have nothing in common.
- **The website as Cloudflare serves it,** built and with its security headers. Closer to the real site, but `scripts/hosting.ts` would have to listen to more than this computer. The browser tests already run on that.
- **Containers for the real site too.** The machine there is small and runs one program, which needs no container.
- **Keeping the charts after a stop.** The emulator has an option to save its data when it stops, but in a try it saved nothing.

## Consequences

- There are two ways to run the site on a computer, with settings written in both `scripts/dev.ts` and `compose.yaml`. The job on GitHub finds it if the second one stops working.
- The first start downloads and builds for a few minutes. After a change to the code, the command has to be run again.
- The versions of Go, Node and Java are also in `docker/`, and have to go up with the others.
- Charts are lost when the database stops, as with `npm run dev`.
- A phone or another computer cannot open the site.
