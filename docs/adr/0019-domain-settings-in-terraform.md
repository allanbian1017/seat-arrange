# 0019: Terraform may change three settings of the whole domain

- **Status:** Accepted, 2026-12-24. Supersedes the part of [0018](0018-cloudflare-in-terraform.md) that left every setting of the whole domain to be checked by hand. [0026](0026-website-on-cloudflare.md) adds a fourth setting: always using `https`
- **Decided by:** The user, in chat, for including the domain. Which settings, and the switch, by Claude while building it

## Context

The user's domain is on Cloudflare, and its setup should not be done by hand either. Three Cloudflare features can break the site: Rocket Loader changes pages, Always Online shows old copies, and Bot Fight Mode can stop students with a puzzle. They can be switched off for a whole domain at once, so other sites on it are affected too.

## Decision

- Terraform turns the three off, unless `DOMAIN_SETTINGS=no` in `deploy/settings` says that another site needs them.
- Terraform reads the domain but does not own it, so it can never delete it. It stops with a clear message if the domain is not active on Cloudflare yet.
- Everything else stays limited to the site's own address, as in 0018.

## Other options

- **Making the domain itself part of Terraform.** Then a mistake could delete the domain's setup on Cloudflare, with every other address on it.
- **Always changing the three settings.** Simpler, but it could surprise someone whose other site uses them.
- **Also setting other options of the domain**, such as always using `https`. The site does not need them, and they affect other sites.

## Consequences

- `setup.sh` lists the changes before making them, but the old values are not kept. Changing to `no` later does not turn the features on again.
- The Cloudflare API token needs two more permissions: Zone Settings and Bot Management.
