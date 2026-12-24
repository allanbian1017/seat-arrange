# 0015: Two shell scripts, copying over Google's gateway

- **Status:** Accepted, 2026-12-24. Superseded by [0016](0016-google-cloud-in-terraform.md) for how `setup.sh` makes things in Google Cloud, and by [0026](0026-website-on-cloudflare.md) for the website; the rest still holds
- **Decided by:** The plan, for what the scripts do. How, by Claude while building it

## Context

One person looks after one machine ([0003](0003-one-free-tier-machine.md)). Setting it up has to be repeatable, because a broken machine is replaced and not repaired. A bad update must not leave the site down.

## Decision

- `deploy/setup.sh` calls Google's `gcloud` program to make the database, network, server account and machine. Each step first looks whether the thing exists, so the script can run again.
- `npm run deploy` builds on your own computer and sends one archive through Google's sign-in gateway (IAP). It uses only what is committed in Git.
- Each version has its own folder in `/opt/seats/versions`, and `current` points at the running one. `release.sh` switches the pointer, restarts the server and asks it for its version. If the right one does not answer within 30 seconds, it switches back. The last three versions stay.
- The machine has its own network, whose only rule lets Google's gateway reach the maintenance port.
- Debian installs security updates, and Cloudflare's updates to `cloudflared`, by itself.
- Both services run without administrator rights. The signing key and the tunnel's token are readable only by the system, which passes each to its own service.
- `cloudflared` writes down the address of a request that fails, and that can be a class link. The system drops those lines before they are saved.

## Other options

- **Terraform.** Better for many machines or people. Here it adds a tool to learn and a state file to look after.
- **A container on the machine.** One more layer to update, and memory is short: 1 GB.
- **Deploying from GitHub.** Convenient, but GitHub would then hold access to the machine with the school's data.

## Consequences

- Deploying needs `gcloud`, Go and Node on your own computer.
- Changing versions is covered by automatic tests with made-up system programs. `setup.sh` and the system services can only be tried on Google Cloud.
- An update stops the site for a few seconds. Students do not lose time, because stops of up to 1 minute change nothing (R66).
- Going back changes only the program, not the data. A version that changes how data is stored needs its own plan for going back.
