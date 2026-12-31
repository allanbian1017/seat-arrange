# 0037: Only a version that was completely online can be gone back to

- **Status:** Accepted, 2026-12-29. Changes how [0026](0026-website-on-cloudflare.md) finds the older website
- **Decided by:** Claude, after remarks in the review of pull request #13

## Context

A deployment puts the server on the machine first, then the website on Cloudflare. If the second step fails, trying again makes a new version. The machine kept the half finished one, and going back chose it by its date. Cloudflare had no website for it, so going back refused, although the version before it was fine. Only the last three were kept, so a few attempts could even remove the last good one.

Three more things could go wrong. Wrangler lists only the ten latest websites, and failed attempts count too, so a good one could drop out of the list. Wrangler also ends as if it had worked when someone answers one of its questions with no. And after going back twice, the next deployment removed the version that worked, because it was the oldest, and kept the two that had been rejected.

## Decision

- After the website is online, `deploy.sh` tells the machine, which puts a file named `online` into the folder of that version. The file holds the number of the website at Cloudflare and the server's address that is built into it. Going back uses that number and looks nothing up. If the server has another address now, going back is refused, because the old website could not reach it.
- The number comes from what Wrangler writes down for other programs. Without a number the website counts as not online, whatever Wrangler ended with.
- Going back gives Wrangler no input, so it cannot ask, and nobody can say no to half of it.
- Installing a version removes the older ones without that file, once the new one answers. It also removes those that going back has left behind, which are newer than the one that ran until then. So the version before the current one is always the one that really ran before it.
- The names of versions begin with their time, and sort them by age. The time comes from the machine, not from the computer that deploys. With a clock that is behind, a new version would count as an old one and could be removed while it runs. The same could happen if two people deploy at once and the older version arrives last. So the machine also refuses a version that is not newer than the running one.
- Going back names the version whose website is back already. The machine refuses if that is no longer the one before, such as when two people go back at once.
- Only then the machine removes all but the last three. So failed attempts never push out a good version.

## Other options

- **Taking the server back when the website fails.** Wrangler can fail after it has already changed the website. The server would then be older than its website, which is the one case that may not work ([0026](0026-website-on-cloudflare.md)).
- **Using the same version name when trying again.** It does not help if the next attempt has a fix, because that is another commit.
- **Asking Cloudflare for its list each time something is removed.** The machine has no rights at Cloudflare, and should not get any.

## Consequences

- If the connection breaks between the last two steps, the version is online but not noted. `deploy.sh` says so, and deploying again solves it.
- Cloudflare can go back to the last 100 versions, so its side needs no cleaning up.
- After going back and deploying something new, the rejected versions are gone from the machine. They are still in Git.
