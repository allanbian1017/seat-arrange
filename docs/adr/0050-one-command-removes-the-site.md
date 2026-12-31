# 0050: One command removes everything, the database included

- **Status:** Accepted, 2026-12-31. Adds to [0016](0016-google-cloud-in-terraform.md) and [0030](0030-deleting-only-marks-a-record.md), which stay in force
- **Decided by:** The user, in the review of pull request #27, that there is one easy way that also deletes the database. How, by Claude

## Context

The user wants to remove the site and set it up again in the same Google project. `terraform destroy` alone cannot do that. It refuses to delete anything while the database is in its record, because `main.tf` says that Terraform may never delete it. It also does not know the website, which `deploy.sh` puts online. The guide first explained every step by hand. The user found that too complex.

## Decision

- `bash deploy/remove.sh` deletes everything that `setup.sh` and `deploy.sh` made. It starts only in a terminal, and only when the project ID is typed. No option skips that.
- **`main.tf` still protects the database, and `setup.sh` still cannot delete it.** The script takes off Google's protection, deletes the database, and only then lets Terraform forget it. Protection against mistakes stays in the file that people edit. Deleting on purpose is a program of its own.
- **0030 still holds for the site.** The server never erases a record. This command is not part of the site: a person runs it to end it.
- **It deletes only what is surely this site's:** what Terraform's record holds, and the Worker that is at `WEB_ORIGIN` and has our name. It changes nothing if the record is missing or does not fit `deploy/settings`, if the Worker has another address or none, or if the database holds collections that are not ours. What it finds under our names but not in the record stays, and it says so at the end.
- **A second run finishes a stopped one.** So whatever proves that something is ours goes last. The Worker goes before its address. Terraform forgets the database only when Google no longer lists it, because `gcloud` answers before it is gone.
- The machine is stopped first, because Cloudflare does not delete a tunnel that is in use.
- Terraform deletes the rest. `remove.sh` and `setup.sh` give it the same values, with the same lines in `common.sh`.
- The website is deleted with Wrangler's sign-in, as `deploy.sh` puts it online. The API token that Terraform uses may not change Workers.

## What stays

The project and its switched-on services, the Google sign-in, the budget, the API token, the domain and its settings. They cost nothing, and a new setup uses them. Terraform cannot put back the earlier settings of the domain, because it never knew them. The key that `gcloud` made for signing in to machines stays in the user's Google account, because it is the same for all machines. Cloudflare keeps the certificate of the website's address, which does no harm.

## Other options

- **Steps by hand in the guide.** Many commands for Google and Cloudflare in the right order, and easy to get wrong.
- **Removing `prevent_destroy` from `main.tf`,** or making it depend on a value. Then a wrong edit or a wrong value could delete every chart in an ordinary `setup.sh`.
- **Shutting down the Google project.** One click, and 30 days to change one's mind. But the project's ID can never be used again, the sign-in has to be made again, and Cloudflare's part stays.
- **Making a backup first.** It needs a storage bucket that has to be removed as well. The script says instead that there is no backup, and the guide says what to save.
- **Undoing the domain's settings.** It would need a note of how they were, which nothing keeps.

## Consequences

- One program of ours can now delete all data. The typed project ID is what stands before it.
- Google keeps the name of a deleted database for [about five minutes](https://docs.cloud.google.com/firestore/native/docs/manage-databases#delete-database). The script says to wait before the next `setup.sh`.
- Without `terraform.tfstate`, the site can only be removed by hand.
- Tests run the script with made-up programs, also with a failure at every step. The whole way was also tried with the real Terraform and its providers against made-up servers. That takes minutes and a large download, so it is not in CI. How Google and Cloudflare really answer shows only in a real run.
