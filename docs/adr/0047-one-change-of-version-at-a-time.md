# 0047: Only one change of the server's version at a time

- **Status:** Accepted, 2026-12-31. Adds to [0037](0037-going-back-to-complete-versions.md), which stays in force
- **Decided by:** The user, in chat, that the machine refuses a second change while one runs. How, by Claude, after a remark in the review of pull request #13

## Context

Installing a version can take a minute or more, because the machine waits until the new server answers. If it does not, the one before it comes back. Nothing stopped a second person from deploying meanwhile. If the second version worked and the first did not, the first deployment then brought its old server back over the newer one. The new website was left with a server older than itself, which is the one case that may not work ([0026](0026-website-on-cloudflare.md)).

[0037](0037-going-back-to-complete-versions.md) already handles two deployments that arrive in the wrong order, and two people who go back one after the other. It does not cover two that overlap.

## Decision

- `release.sh` on the machine takes a lock before it installs a version or goes back, and keeps it until it ends. That includes bringing the old version back. Whoever comes meanwhile is refused, and changes nothing on the machine. They are told to wait a minute and look at which version runs before they try again.
- The lock is `flock` on `/opt/seats/lock`. Debian always has this program. The system holds the lock and not the file, so it is gone when the script and the programs it started have ended, for any reason, also if it was killed or the machine restarted. If only the script is killed, a program it started, such as the restart of the server, still finishes under the lock.
- **Noting that the website is online** takes the same lock, because it also removes all but the last three versions. A version that is being installed would count as one of them, and if it then failed, a good one would be gone.
- **Asking for the version before the current one** takes it too. `deploy.sh` asks this before it takes the website back, so whoever goes back is refused before anything has changed.
- Listing the versions needs no lock.
- Going back runs the script of the version that is running, so every version has to use the same lock. No version without it was ever put online.

## Other options

- **Waiting for the other one to finish.** The second person would not know why nothing happens. After the wait, their version may no longer be the right one.
- **A file or folder that says "busy".** It stays behind after a crash, and someone has to notice and delete it.
- **Checking again just before the old version comes back.** It is one more special case, and there is still a moment between the check and the change.
- **A lock for the whole deployment, with the website.** The website is put online from the computer of whoever deploys. If that computer goes away, the machine could not tell when to let go.

## Consequences

- If noting is refused, the website is online and the machine does not know it. `deploy.sh` says that it has no confirmation and ends with an error, as for a broken connection ([0037](0037-going-back-to-complete-versions.md)). Deploying again solves it, unless someone else is going back at that moment.
- Two people can still go back at the same moment and both take the website back, to the same version. If the first is done by then, the second is told that this version runs already. If not, the second is refused at the server. Someone can also have put a new version online in between. `npm run deploy:back` always goes back one version from the one that is running, so trying again could lead to another version than the one meant. The scripts cannot know what two people want. So the message says to look at which version runs, to go back again only if that leads to the right one, and to agree with the other person first.
- The website is not covered. Someone can still install a version while the website of another is on its way to Cloudflare. The first one is then told that their version could not be noted. And someone can go back while the website of the newest version is on its way. Both commands can then succeed and leave that website with the older server. The guide says not to do this.
- If the script is killed halfway, the lock is gone, but the machine stays as it was at that moment. The next deployment that works puts it right.
- macOS has no `flock`, so the tests there use a small program that asks the system for the same lock. On GitHub they use the real one.
