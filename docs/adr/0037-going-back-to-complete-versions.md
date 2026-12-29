# 0037: Only a version that was completely online can be gone back to

- **Status:** Accepted, 2026-12-29. Adds to [0026](0026-website-on-cloudflare.md)
- **Decided by:** Claude, after a remark in the review of pull request #13

## Context

A deployment puts the server on the machine first, then the website on Cloudflare. If the second step fails, trying again makes a new version. The machine kept the half finished one, and going back chose it by its date. Cloudflare had no website for it, so going back refused, although the version before it was fine. Only the last three were kept, so a few attempts could even remove the last good one.

## Decision

- After the website is online, `deploy.sh` tells the machine, which puts a file named `online` into the folder of that version.
- Installing a version removes the older ones without that file, once the new one answers.
- Only then the machine removes all but the last three. So failed attempts never push out a good version.

## Other options

- **Taking the server back when the website fails.** Wrangler can fail after it has already changed the website. The server would then be older than its website, which is the one case that may not work ([0026](0026-website-on-cloudflare.md)).
- **Using the same version name when trying again.** It does not help if the next attempt has a fix, because that is another commit.
- **Asking Cloudflare for its list each time something is removed.** The machine has no rights at Cloudflare, and should not get any.

## Consequences

- If the connection breaks between the last two steps, the version is online but not noted. `deploy.sh` says so, and deploying again solves it.
- Cloudflare keeps many more versions than the machine, so its side needs no cleaning up.
