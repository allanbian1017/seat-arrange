# 0050: One command removes everything, the database included

- **Status:** Accepted, 2026-12-31. Adds to [0016](0016-google-cloud-in-terraform.md) and [0030](0030-deleting-only-marks-a-record.md), which stay in force
- **Decided by:** The user, in the review of pull request #27, that there is one easy way that also deletes the database. How, by Claude and Gemini

## Context

The user wants to remove the site and set it up again in the same Google project. `terraform destroy` alone cannot do that. It refuses to delete anything while the database is in its record, because `main.tf` says that Terraform may never delete it. It also does not know the website, which `deploy.sh` puts online. The guide first explained every step by hand. The user found that too complex.

## Decision

- `bash deploy/remove.sh` deletes everything that `setup.sh` and `deploy.sh` made. It starts only in a terminal, and only when the project ID is typed. No option or variable skips that.
- **It signs in if needed.** If `gcloud` or Wrangler is not signed in, the script runs `gcloud auth login` or `npx wrangler@4.177.0 login` itself. Only the Cloudflare API token is still asked for, because it is stored nowhere.
- **`main.tf` still protects the database, and `setup.sh` still cannot delete it.** The script takes off Google's protection, deletes the database, and only then lets Terraform forget it. Protection against mistakes stays in the file that people edit. Deleting on purpose is a program of its own.
- **0030 still holds for the site.** The server never erases a record. This command is not part of the site: a person runs it to end it.
- **It deletes only what is surely this site's:** what Terraform's record holds, and the Worker that is at `WEB_ORIGIN` and has our name. All ownership checks run before the first deletion: it stops without deleting anything if `terraform.tfstate` is missing or does not fit `deploy/settings` (project, Cloudflare account, zone, and server DNS name), if the Worker has another address or none, or if the database holds collections other than `charts`, `rounds` and `teachers`. What it finds under our names at the end but not in the record stays, and it says so.
- **A second run finishes a stopped one, and a run after full removal succeeds.** Whatever proves ownership goes last: the Worker goes before its address, and Terraform forgets the database only after Google no longer lists it (because `gcloud` returns before deletion completes). `deploy/terraform/terraform.tfstate` stays in place, empty, when done; the script never deletes, renames or replaces it.
- The machine is stopped first, because Cloudflare does not delete a tunnel with open connections.
- Terraform deletes the rest. `remove.sh` and `setup.sh` give it the same values, with the same lines in `common.sh`.
- The website is deleted with Wrangler's own OAuth sign-in (with `CLOUDFLARE_API_TOKEN` unset when calling Wrangler), because Terraform's API token may not touch Workers.

## What stays

The Google project and its switched-on services, the Google sign-in, the budget, the Cloudflare API token, the domain and its settings, the key `gcloud` uses for machines, and maybe the certificate for `WEB_ORIGIN`. They cost nothing, and a new setup uses them again. Terraform cannot put back the domain's earlier settings, because it never knew them.

## Other options

- **Steps by hand in the guide.** Many commands for Google and Cloudflare in the right order, and easy to get wrong.
- **Removing `prevent_destroy` from `main.tf`,** or making it depend on a value. Then a wrong edit or a wrong value could delete every chart in an ordinary `setup.sh`.
- **Shutting down the Google project.** One click, and 30 days to change one's mind. But the project's ID can never be used again, the sign-in has to be made again, and Cloudflare's part stays.
- **Making a backup first.** It needs a storage bucket that has to be removed as well. The script and the guide warn instead that there is no backup.
- **Undoing the domain's settings.** It would need a note of how they were, which nothing keeps.

## Consequences

- One program of ours can now delete all data. The typed project ID stands before it.
- Google keeps the name of a deleted database for [about five minutes](https://docs.cloud.google.com/firestore/native/docs/manage-databases#delete-database). The script says when `setup.sh` can run again.
- Without `terraform.tfstate`, the site can only be removed by hand.
- Unit tests run the script offline with made-up programs, including failures at every step. A separate offline simulation also runs the real Terraform and providers against made-up servers; it is not in CI because it needs minutes and provider downloads. How Google and Cloudflare really answer shows only in a real run.
