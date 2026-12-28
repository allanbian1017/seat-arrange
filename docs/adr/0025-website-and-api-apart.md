# 0025: The website and the API each have an address of their own

- **Status:** Accepted, 2026-12-24. Supersedes the part of [0004](0004-cloudflare-tunnel.md) about one address for everything
- **Decided by:** The user, in the review of the pull request and in chat, for taking the pages out of the server, for the two addresses and for the cookie. How, by Claude

## Context

The Go server also handed out the website. It had to choose between the sign-in page and the charts, set security rules for each page, and know where the built files are. That is not the job of a server that keeps charts, and it tied every change of a page to the server.

## Decision

- **`seat.` is the website:** built files, served by Cloudflare from its own network. Nothing of ours runs there.
- **`api-seat.` is the Go server,** behind the tunnel. It answers with JSON and has no pages, so its addresses need no `/api` in front.
- **The page decides what to show.** It asks the API who is signed in, and goes to `/sign-in` if nobody is.
- **Google's button gives its token to the page,** which sends it once to `POST /auth/google`. Before, Google sent it straight to the server, which then had to send the browser on to a page.
- **Our own token stays in an `HttpOnly` cookie,** which belongs to `api-seat.` alone. Both addresses are on the same domain, so browsers treat them as one site, and the cookie can be `Strict`.
- **The server allows one website,** named in `WEB_ORIGIN`, to read its answers and make changes from a browser. It refuses changes from every other page, also from other addresses on the same domain.

## Other options

- **One address, where Cloudflare sends `/api` to the tunnel.** The browser then needs no permission to use the API. But website and API would still share one address, and their paths could clash.
- **Our token in a request header.** Other sites could then never use it. But the page would have to keep the token where any script on the page can read it, and a reload would lose it or need it stored.
- **`api.seat.`** as the name. Cloudflare's free certificate covers only one level below the domain.

## Consequences

- The server is smaller: no files, no page rules, and no forms or redirects for Google.
- Pages come from a Cloudflare location near the visitor. When the machine is down, the page still opens and says so.
- Website and server are put online separately and can be different versions for a moment. The server goes first, so it must keep working with the website before it.
- Before a change, browsers first ask the API whether it is allowed. They remember the answer for up to two hours, so this costs little.
- The website has to be built with the address of the API.
- The cost stays the same. The machine is still needed for the API.
- C15 and Q25 of the spec speak of one "seats" address. There are now two, and only the API is on the Google machine.
