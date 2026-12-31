# 0018: Cloudflare described in Terraform, without its secrets

- **Status:** Accepted, 2026-12-24. Supersedes the part of [0016](0016-google-cloud-in-terraform.md) that left Cloudflare out. Superseded by [0019](0019-domain-settings-in-terraform.md) for settings of the whole domain, and by [0026](0026-website-on-cloudflare.md) for what the server does with pages and `http`
- **Decided by:** The user, in chat, for using Terraform and for keeping private information out of Git. How, by Claude while building it

## Context

[0016](0016-google-cloud-in-terraform.md) left Cloudflare to be set up by hand, because the tunnel's token would be readable in Terraform's state file. That turned out to be avoidable: the token gets there only if Terraform chooses the tunnel's secret or reads the token.

## Decision

- Terraform makes the tunnel, its route and the one address record. Cloudflare chooses the secret, and Terraform never reads the token. A test checks this.
- `setup.sh` fetches the token from Cloudflare and passes it straight to the machine.
- The user's Cloudflare API token is typed in on each run and not saved.
- Terraform changes nothing that affects the rest of the domain. The server does two things itself instead: it sends visitors from `http` to `https`, and marks its pages so that Cloudflare does not add to them.
- Git ignores settings, state, plans and key files. A test before each commit, and on GitHub, also fails if such a file or anything that looks like a key is in Git.

## Other options

- **Cloudflare's rules for one address** (configuration and redirect rules). Terraform takes over the whole list of such rules for a domain, which could clash with the user's other sites.
- **The state in Git, encrypted.** Nothing to lose, but the repository is public, and a mistake would publish it.

## Consequences

- One token to make by hand, instead of a tunnel, a route and a token to paste.
- A few Cloudflare features still have to be checked by hand, because they apply to the whole domain.
- The Cloudflare plugin has not been tried on a real account yet.
