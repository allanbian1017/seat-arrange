# 0016: Google Cloud described in Terraform

- **Status:** Accepted, 2026-12-24. Supersedes the part of [0015](0015-deploying-over-googles-gateway.md) about how `setup.sh` makes things in Google Cloud. Superseded by [0018](0018-cloudflare-in-terraform.md) for leaving Cloudflare out
- **Decided by:** The user, in chat, for Terraform. How, by Claude while building it

## Context

`setup.sh` made the database, network, server account and machine with a list of `gcloud` commands. It could add what was missing, but not show or correct what had changed.

## Decision

- `deploy/terraform/main.tf` describes everything in Google Cloud. `setup.sh` applies it with the values from `deploy/settings`, then prepares the machine. `setup.sh plan` only shows the differences.
- Terraform borrows `gcloud`'s sign-in for the run. No key is stored.
- The database is protected twice: Terraform refuses to delete it, and so does Google. A newer Debian image does not replace the machine.
- Terraform's record of what it made (the state) is a file on the computer that runs it, not in Git.
- A test with a made-up Google checks that the machine stays in the free tier and that only Google's gateway can reach it. CI runs it.

## What stays outside Terraform

- **The machine's software, the signing key and the tunnel's token.** Terraform would write the secrets into its state file in readable form.
- **Cloudflare**, for the same reason: making the tunnel there puts its token in the state.
- **Google sign-in and the budget.** They are set up once, by hand.
- **New versions of the site.** `npm run deploy` stays as it is.

## Other options

- **Keeping the `gcloud` commands.** One tool fewer, but changes made by hand in the console stay unnoticed.
- **The state in a Google storage bucket.** Better when several people or computers run it. It needs a bucket made by hand first, and can be added later without making anything again.

## Consequences

- Setting up needs Terraform as well as `gcloud`.
- If the state file is lost, nothing online breaks, but each part has to be imported before the next change.
- The first run on the real Google Cloud is still to come.
