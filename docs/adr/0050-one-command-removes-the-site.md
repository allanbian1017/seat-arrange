# 0050: One command removes everything, the database included

- **Status:** Accepted, 2026-12-31. Adds to [0016](0016-google-cloud-in-terraform.md) and [0030](0030-deleting-only-marks-a-record.md), which stay in force
- **Decided by:** The user, in the review of pull request #27, that there is one easy way that also deletes the database. How, by Claude and Gemini

## Context

The user wants to remove the site and set it up again in the same Google project. `terraform destroy` alone cannot do that. It refuses to delete anything while the database is in its record, because `main.tf` says that Terraform may never delete it. It also does not know the website, which `deploy.sh` puts online. The guide first explained every step by hand. The user found that too complex.

## Decision

- `bash deploy/remove.sh` deletes everything that `setup.sh` and `deploy.sh` made. It starts only in a terminal, and only when the project ID is typed. No option or variable skips that.
- **It signs in if needed.** If `gcloud` or Wrangler is not signed in, the script runs `gcloud auth login` or `npx wrangler@4.177.0 login` itself. Only the Cloudflare API token is still asked for, because it is stored nowhere.
- **`main.tf` still protects the database, and `setup.sh` still cannot delete it.** The script takes off Google's protection, deletes the database, and only then lets Terraform forget it. If it stops while deleting the database, it warns that delete protection may be off and `setup.sh` turns it on again.
- **0030 still holds for the site.** The server never erases a record. This command is not part of the site: a person runs it to end it.
- **It compares the record with live resources before asking.** The managed record list comes from `terraform state list` (the saved state file, without `data.`), so manually deleted parts still count as ours and are cleared from state. `terraform plan -refresh-only` reads everything without changing it. The script stops with nothing deleted if conflicting Terraform CLI overrides (`TF_CLI_ARGS`, `TF_CLI_ARGS_plan/destroy/show/state`, `TF_WORKSPACE`) are set, if `terraform.tfstate` is missing, holds child modules or resources not described in `main.tf`, if any live or saved-and-missing entry does not fit `deploy/settings` and `main.tf` (names, zone/region, network/subnet/service-account/IAM/tunnel relationships, `(default)` database, CNAME target derived from the tunnel ID), shows a changed live identity (`uid`, `unique_id`, `instance_id`, `network_id`, `subnetwork_id`, `firewall_id`, or DNS `name`/`type`/`content`), finds an extra `attached_disk` on the machine, or finds any tunnel ingress rule other than `API_ORIGIN` and the `http_status:404` fallback (also querying Cloudflare's live tunnel configuration when the config is absent from state). Missing resources and normal drift (a stopped machine, disabled protection, changed tunnel service, DNS comment) are allowed so a second run finishes. After `terraform destroy`, the script re-reads `terraform state list` and refuses to claim success if any managed entry remains; the final DNS check queries `A`, `AAAA` and `CNAME` separately so other record types cannot hide them behind pagination.
- **Names and addresses cannot tell two setups with the same addresses apart.** An empty record therefore asks nothing, deletes nothing, and only runs the final check (reporting anything found as possibly belonging to a newer setup). An existing Worker counts as ours only if it has our name, its sole address is `WEB_ORIGIN`, and the record holds the tunnel. The database is deleted only if it is in the record and `listCollectionIds` returns no `nextPageToken` and no collection other than `charts`, `rounds` and `teachers`.
- **"Gone" only when Google says so.** The script checks `GET .../databases/(default)` directly instead of listing databases: only HTTP 404 or a `deleteTime` means gone; any other answer stops the script.
- **A second run finishes a stopped one.** Whatever proves ownership goes last: the Worker goes before its address, and Terraform forgets the database only after Google reports it gone (`gcloud` returns before deletion finishes). `deploy/terraform/terraform.tfstate` stays in place, empty, when done; the script never deletes, renames or replaces it.
- The machine is stopped first, because Cloudflare does not delete a tunnel with open connections.
- Terraform deletes the rest. `remove.sh` and `setup.sh` give it the same values, with the same lines in `common.sh`.
- The website is deleted with Wrangler's own OAuth sign-in (with `CLOUDFLARE_API_TOKEN` unset when calling Wrangler), because Terraform's API token may not touch Workers.

## Limits

The command is for an unchanged deployment from `setup.sh` and, if used, `deploy.sh`. Use the state written by those scripts or by an earlier removal attempt, in the default Terraform workspace. Hand edits or imports into `terraform.tfstate`, any `TF_CLI_ARGS*` or `TF_WORKSPACE` overrides, and a different workspace saved by Terraform are outside this scope. The preflight does not catch every override or every mismatch between the saved state and the live database.

The Worker serves this site at one custom domain. Shared Workers, Workers with extra routes, and account listings that need more than one page are outside scope. So are manually changed Firestore databases or fields, IAM bindings, project service settings, and tunnel routes for other services. The user accepted these limits in PR #27 and kept the one-command removal for the setup in the guide. [Independent review](https://github.com/allanbian1017/seat-arrange/pull/27#issuecomment-8251152141).

## What stays

The Google project and its switched-on services, the Google sign-in, the budget, the key `gcloud` uses for machines, the Cloudflare API token, the domain and its settings, and maybe a certificate for `WEB_ORIGIN`. They add no charges beyond the domain, and a new setup uses them again. Terraform cannot put back the domain's earlier settings, because it never knew them.

## Other options

- **Steps by hand in the guide.** Many commands for Google and Cloudflare in the right order, and easy to get wrong.
- **Removing `prevent_destroy` from `main.tf`,** or making it depend on a value. Then a wrong edit or a wrong value could delete every chart in an ordinary `setup.sh`.
- **Shutting down the Google project.** One click, and 30 days to change one's mind. But the project's ID can never be used again, the sign-in has to be made again, and Cloudflare's part stays.
- **Making a backup first.** It needs a storage bucket that has to be removed as well. The script and the guide warn instead that there is no backup.
- **Undoing the domain's settings.** It would need a note of how they were, which nothing keeps.

## Consequences

- One program of ours can now delete all data. The typed project ID stands before it.
- Accepted limits: the script does not notice a database replaced while the confirmation prompt is on screen, a Worker replaced under our name at our own address (that website is shown before the project ID is typed), or a replaced boot disk of the machine.
- Google keeps the name of a deleted database for [about five minutes](https://docs.cloud.google.com/firestore/native/docs/manage-databases#delete-database). The script says when `setup.sh` can run again.
- Without `terraform.tfstate`, the site can only be removed by hand.
- Unit tests run the script offline with made-up programs, including failures at every step. A separate offline simulation also runs the real Terraform and providers against made-up servers and takes several minutes. For a setup nobody had changed by hand, the user's real removal succeeded at commit `ba1594c`, followed by a successful new setup and deploy from `main`.
