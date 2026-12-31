# 0026: The website is put on Cloudflare with its own program, Wrangler

- **Status:** Accepted, 2026-12-24. Supersedes [0017](0017-website-served-from-the-machine.md), and the parts of [0015](0015-deploying-over-googles-gateway.md) about one archive for everything, of [0018](0018-cloudflare-in-terraform.md) about what the server does with pages and `http`, and of [0019](0019-domain-settings-in-terraform.md) about which settings of the domain may change. How the older website is found when going back changed with [0037](0037-going-back-to-complete-versions.md)
- **Decided by:** The user, in chat, for serving the website apart from the server. How, by Claude

## Context

[0025](0025-website-and-api-apart.md) took the pages out of the server. The built files need another place. That place has to be free, belong to the user's domain, and follow the rules in `src/_headers` and `src/_redirects`.

## Decision

- **Cloudflare Workers serves the files,** without any program of ours. `deploy/wrangler.jsonc` describes it. The website is only at our own address, not at one of Cloudflare's as well.
- **Wrangler puts them there,** as the last step of `npm run deploy`. Its version is fixed in `deploy.sh`. It also makes the address on the domain. Terraform keeps making everything for the server.
- **Server first, then website.** If the new server cannot be reached, the website is not changed. `npm run deploy:back` goes the other way round. So the server has to work with the website of its own version and the one before it, and with no others.
- **Both carry the same version name.** Going back looks it up at Cloudflare first, and changes nothing if the older website is gone.
- **The user signs in once** with `wrangler login`. Its rights stay on that computer, outside the project's folder.
- **Cloudflare sends visitors from `http` to `https`** for the whole domain, because the server no longer sees who opens a page. This is a fourth setting behind `DOMAIN_SETTINGS`.

## Other options

- **Cloudflare Pages.** It does the same, but Cloudflare recommends Workers for new websites.
- **Terraform for the website too.** One tool less, but each deployment would then need the state file and the broad API token of `setup.sh`.
- **Deploying from GitHub.** GitHub would hold a key to the user's domain, and the server could not go first.
- **A redirect rule for one address** instead of the whole domain. Terraform would take over the domain's whole list of such rules, as 0018 explains.

## Consequences

- Files are free on Cloudflare, without a limit on visits. The machine costs the same as before.
- One more program and one more sign-in for deploying.
- An address that the website uses cannot be taken out of the server in one step. First a website that does without it has to be online.
- With `DOMAIN_SETTINGS=no`, somebody who types the address without `https` for the first time gets a page that cannot reach the server.
- Automatic tests cover the order and going back, with made-up programs. Wrangler has read the built website in a dry run, but has not put it on a real account yet.
