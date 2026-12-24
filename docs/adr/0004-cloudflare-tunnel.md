# 0004: Own domain through a Cloudflare Tunnel

- **Status:** Accepted, 2026-12-24. Superseded by [0025](0025-website-and-api-apart.md) for using one address for everything; the tunnel now leads only to the API
- **Decided by:** the user, in chat, for the domain and for data passing through Cloudflare (Spec v8, Q23 and Q25). The plan chose the tunnel

## Context

Google sign-in needs a proper `https` address, and the machine in [0003](0003-one-free-tier-machine.md) has none of its own. The user has a domain on Cloudflare.

## Decision

Use a `seats` address on that domain. Connect it with Cloudflare Tunnel: a program on the machine calls out to Cloudflare, which passes visitors' requests back through that connection.

## Other options

- **Opening the web ports on the machine**, with our own certificate. Cloudflare would not see the traffic, but the small machine would face the internet directly.
- **A Google load balancer.** It adds a fixed monthly charge.

## Consequences

- No web port is open on the machine. Cloudflare provides `https` and stands in front if the site is flooded.
- The tunnel is included in every Cloudflare plan, the free one too.
- Cloudflare can see the traffic it passes on, including student names and numbers. The user confirmed that this is allowed.
- Cloudflare features that change pages or keep copies of them must be off.
- If Cloudflare is down, the site cannot be reached. The server cannot tell, so student periods keep running.
- The tunnel's token is a secret that stays on the machine.
- The domain must be connected before the school trial after step 3.
