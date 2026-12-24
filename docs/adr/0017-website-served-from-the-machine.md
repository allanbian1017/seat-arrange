# 0017: The website is served from the same machine

- **Status:** Superseded by [0026](0026-website-on-cloudflare.md). Accepted, 2026-12-24, for the first version
- **Decided by:** The user, in chat, after comparing the cost

## Context

The built website is only files: about 1.3 MB, mostly the Excel reader. They could be served by the Go server on the machine from [0003](0003-one-free-tier-machine.md), or by a service made for static files.

## Decision

The Go server hands out the website from the machine, at the same address as everything else. `npm run deploy` installs the website and the server together.

## Other options

- **Cloudflare Pages.** Free, and closer to Taiwan. It does not save the machine's $3.65 a month, because the server still needs the machine and its internet address.
- **Firebase Hosting.** Normally free too, with the same limits to what it saves.
- **A Google storage bucket behind a load balancer.** About $18 a month more.

## Consequences

- The website and the server always match, and going back a version takes both back.
- With one address, sign-in cookies and the rules against foreign requests stay simple.
- While the machine is down, the page does not open at all.
- A first visit fetches files from Oregon, unless Cloudflare has a copy nearby. If the school trial shows that this is too slow, Cloudflare Pages is the first thing to try.
