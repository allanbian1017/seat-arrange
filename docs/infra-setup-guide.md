# Putting the site online

Cloudflare serves the website. One small Google machine runs the server that the website asks for everything, and Cloudflare passes those requests on to it. Expect **about US$3.65 a month**; the [plan](student-seat-choice-plan.md#monthly-cost) shows why.

You need: a Google account with a payment card, your domain on Cloudflare, and this folder on a computer with Node 24, Go, [`gcloud`](https://cloud.google.com/sdk/docs/install) and [Terraform](https://developer.hashicorp.com/terraform/install) 1.9 or later. The commands are for macOS or Linux. Allow about an hour, without section 6. You choose two addresses on your domain, both right under it:

| Address | In this guide | What is there |
|---|---|---|
| Website | `seat.example.com` | The pages people open, on Cloudflare |
| Server | `api-seat.example.com` | Nothing to look at. The pages ask it for data |

## Setting up, once

### 1. Google Cloud project
1. In the [Google Cloud console](https://console.cloud.google.com/projectcreate), create a project. Note its **project ID**.
2. Under **Billing**, connect the project to a billing account. The free machine is one per billing account, so use an account that does not run one already.
3. Under **Billing → Budgets & alerts**, create a budget of $10 for this project, with email alerts. It warns you; it does not stop the spending.

### 2. Google sign-in
In the console, open **Google Auth Platform**.

1. Press **Get started** and fill in:
   - App name: the name of your site. It must not look like a name of Google's or of another organization
   - User support email: choose from the list, which has your own address and the Google Groups you manage. People who sign in may see it
   - Audience: **External**
   - Contact information: an address you read. Google writes there when something about the app has to change

   Read Google's user data policy at the end. If you agree, accept it and press **Continue**, then **Create**.
2. Under **Branding**, add `example.com` to **Authorized domains**, and save. That is your domain without `seat.`, and it covers every address on it. Google wants it there before you enter the website's address in step 4. If it asks for proof that the domain is yours, do step 2 of section 6 now; the domain has to be active in Cloudflare for that (section 3). The logo and the three links can stay empty for now.
3. Under **Data Access**, add no scopes. Google's standard ones for signing in (`openid`, `email` and `profile`) are enough.
4. Under **Clients**, create a client of the type **Web application**:
   - Authorized JavaScript origin: `https://seat.example.com`, the address of the website
   - Authorized redirect URIs: leave this empty
5. Note the **client ID**. The site does not use the client secret.

Leave the app in **Testing** for now. The console refuses **Publish app** without a home page and a privacy policy, which this site does not have yet; see section 6. You do not have to add test users: [everyone can sign in](https://support.google.com/cloud/answer/15549945) to an app in Testing that uses only the standard scopes. Any other scope ends that. The same page says that people see no warning, but another of Google's pages mentions one.

If teachers use school-managed Google accounts, the school's Google administrator may have to allow this app.

### 3. Domain and Cloudflare
Your domain has to be **Active** in the Cloudflare dashboard. A domain bought from Cloudflare is active from the start.

1. Under **My Profile → API Tokens**, choose **Create Token → Custom token** and give it these permissions:

   | | | |
   |---|---|---|
   | Account | Cloudflare Tunnel | Edit |
   | Zone | Zone | Read |
   | Zone | DNS | Edit |
   | Zone | Zone Settings | Edit |
   | Zone | Bot Management | Edit |

   Under **Zone Resources**, include only your domain. Keep the token in a password manager: `setup.sh` asks for it on every run and does not save it.
2. Choose `yes` or `no` for `DOMAIN_SETTINGS`. This is not something in Cloudflare. It is a line in `deploy/settings`, a file on your own computer that you make in section 4, and `setup.sh` reads it there. It says who takes care of four settings in Cloudflare, which count for the whole domain at once:

   | Setting | Has to be | Where it is, after you choose your domain in Cloudflare | Otherwise |
   |---|---|---|---|
   | [Rocket Loader](https://developers.cloudflare.com/speed/optimization/content/rocket-loader/enable/) | Off | **Speed → Settings → Content Optimization** | The pages can break |
   | [Always Online](https://developers.cloudflare.com/cache/how-to/always-online/) | Off | **Caching → Configuration** | People can get an old copy of a page |
   | [Bot Fight Mode](https://developers.cloudflare.com/bots/get-started/bot-fight-mode/) | Off | **Security → Settings**, filtered by **Bot traffic** | The site's requests can be held up or refused |
   | [Always Use HTTPS](https://developers.cloudflare.com/ssl/edge-certificates/additional-options/always-use-https/) | On | **SSL/TLS → Edge Certificates** | Someone who types the address without `https` can get a page that does not reach the server |

   - `yes`: `setup.sh` sets all four for you. Before its first run, look at the four in Cloudflare and note how they are now: nothing puts them back if you remove the site later. Choose this if the domain has no other site, or none that needs them otherwise. Look under **DNS → Records** first: other names there can be other sites or tunnels of yours.
   - `no`: `setup.sh` leaves them alone, and the token does not need the last two permissions. Take care of the four yourself, for both addresses.
   - If you change from `yes` to `no` later, run `setup.sh` once with a token that still has all permissions. Terraform reads the settings one last time and leaves them as they are.
3. If you ever made a cache rule that says "cache everything", exclude both addresses from it.

`setup.sh` makes the tunnel and the server's address. `npm run deploy` makes the website's address. Cloudflare provides the `https` certificates by itself. If the server's address already exists on your domain, `setup.sh` stops and does not change it; for the website's, `npm run deploy` asks first, so run it in a terminal. It never touches other addresses, and it cannot delete or move the domain.

### 4. Putting it online
The website becomes a Worker at Cloudflare, with the `name` in `deploy/wrangler.jsonc`. If your account already has another Worker with that name, change it there and commit that first, or it is replaced without a question.

```sh
gcloud auth login
cp deploy/settings.example deploy/settings   # then fill in the values; section 3 explains DOMAIN_SETTINGS
npm ci
bash deploy/setup.sh
npx wrangler@4.177.0 login                   # for the website on Cloudflare; once is enough
npm run deploy
```

`setup.sh` first lets Terraform list what it will make: the database, network, server account and machine in Oregon, and the tunnel and address in Cloudflare. Type `yes` to go on. Then it prepares the machine. The database cannot be moved later without copying the data. If the script stops halfway, run it again; it carries on with what is missing. Google can take a few minutes to switch on its services the first time.

Everything it makes is described in [main.tf](../deploy/terraform/main.tf). Terraform notes what it made in `deploy/terraform/terraform.tfstate`, a file that Git ignores. It holds no keys or tokens, but it does describe your project, so do not share it. **Keep it**, and run `setup.sh` from the same folder each time. Without the file, Terraform stops with "already exists" errors; see below.

`npm run deploy` first installs the server on the machine and checks that it answers. Then it gives the website to Cloudflare. If you have more than one Cloudflare account, say which one with `export CLOUDFLARE_ACCOUNT_ID=…`; the number is in the dashboard's address.

### 5. First visit
Open the website's address and sign in with the admin's Google account. At `/admin`, add the teachers' email addresses.

### 6. Publishing the Google sign-in
Testing is meant for trying things out; for regular use, Google wants the app published. **This site does not have the pages from step 1 yet**, so stop here until you have them.

1. Have these pages ready, open to everyone and on your domain. The console does not publish the app without the addresses of the first two:
   - A home page that names the site, says what it does and links to the other two. A page with only the sign-in does not count
   - A privacy policy that says what the site does with people's Google data
   - Terms of service. The console does not mention them when it refuses to publish, but [Google's rules](https://developers.google.com/identity/protocols/oauth2/policies) and its [help for Branding](https://support.google.com/cloud/answer/15549049) ask for them. Its [guide for sign-in](https://developers.google.com/identity/gsi/web/guides/get-google-api-clientid) calls them optional
2. Prove that the domain is yours. In [Search Console](https://search.google.com/search-console), use a Google account that is an owner or editor of the project, and add `example.com` as a **Domain** property. Follow the steps for Cloudflare if it offers them. Otherwise it gives you a TXT record: in Cloudflare, add it under **DNS → Records** with the name `@`, then press **Verify** in Search Console. Google can take two or three days to see the record. Keep it there afterwards.
3. In **Google Auth Platform**, under **Branding**, enter the links to the pages, and a logo if you want one. Save.
4. Under **Audience**, press **Publish app**.
5. Under **Branding**, press **Verify Branding**. This usually takes a few minutes, but some days if someone at Google has to look at it. Then press **Publish branding** within seven days.

Until step 5 is done, people see your domain in place of the app's name and logo. Google's [overview](https://developers.google.com/identity/protocols/oauth2/production-readiness/overview) says that everyone can still sign in meanwhile, but its [help for getting started](https://support.google.com/cloud/answer/15544987) says that a published app has to be verified first. So do steps 4 and 5 when no class needs the site, and check with an account from outside the project. If you change the name, the logo, a link or an authorized domain later, do step 5 again.

## Before the first real class list

- [ ] The address opens, and Google sign-in works
- [ ] A teacher can sign in whose Google account has no access to the project and is not one of its test users
- [ ] It works on the school's network, on a school computer, and on an iPhone and an Android phone using mobile data
- [ ] A school-managed Google account can sign in, if teachers will use one
- [ ] Someone who is not on the list is refused
- [ ] The Google sign-in is published and its branding verified (section 6). Google means Testing for trials, so use made-up class lists until then
- [ ] A rehearsal with a made-up class and at least three students, one of them on a computer. One student misses their period, one pick is cancelled, and the machine is stopped for five minutes
- [ ] Google's billing page agrees with the estimate afterwards

To stop the machine for the rehearsal, and start it again (put your own project ID in place of `my-seats-project`, here and below):
```sh
gcloud compute instances stop seats --zone=us-west1-b --project=my-seats-project
gcloud compute instances start seats --zone=us-west1-b --project=my-seats-project
```

## Every day

| To | Do |
|---|---|
| Put a new version online | Commit it, then `npm run deploy`. The server stops for a few seconds. If the new one does not answer, the old one comes back by itself, and the website is not changed. If you answer one of Wrangler's questions with no, the script ends with an error. Run it again |
| Go back a version | `npm run deploy:back`. It takes the website back, then the server. Saved charts stay. The version you left is removed with the next `npm run deploy` |
| See the versions | `npm run deploy:list`. The last three that were completely online are kept |
| Change the admin or the client ID | Change `deploy/settings`, then `bash deploy/setup.sh`. The current admin loses that right |
| Change an address | Change it in `deploy/settings`, then `bash deploy/setup.sh` and `npm run deploy`. Change the website's address also in the Google sign-in client. If it is on another domain, first add that one under **Branding → Authorized domains** and prove that it is yours (section 6, step 2). If the app is published and its authorized domains or a link under **Branding** change, do steps 3 and 5 of section 6. Only then delete the website's old address in Cloudflare. After a change of the server's address, `npm run deploy:back` refuses to go back to a version from before it, and says what to do instead |
| See what differs from the description | `bash deploy/setup.sh plan`. It changes nothing |
| Change something in Google Cloud or Cloudflare | Change `deploy/terraform/main.tf`, then `bash deploy/setup.sh`. Read the list before typing `yes`, above all anything marked "destroyed" or "replaced" |
| Replace the tunnel's token | Refresh it in Cloudflare, then `bash deploy/setup.sh`. It fetches the new one |
| Read the server's log | `gcloud compute ssh seats --zone=us-west1-b --tunnel-through-iap --project=my-seats-project --command='sudo journalctl -u seats -n 100'` |

Only one person at a time can change the server's version. If someone else is putting one online or going back, the script says so and stops. Wait a minute, and look at `npm run deploy:list` before you try again. If you still need to, agree with them first. This does not cover the website, so do not go back while someone else's `npm run deploy` is still running.

Security updates install by themselves. If one needs a restart of the machine, that happens at 04:00 Taiwan time. A new version of `cloudflared` restarts the tunnel at once, which takes a few seconds.

## When something is wrong

- **The website opens but says it cannot reach the server.** Open `https://api-seat.example.com/healthz`. If it shows a version, compare `WEB_ORIGIN` in `deploy/settings` with the website's address. If it shows an error, check in Cloudflare that the tunnel is "healthy". If it is, the server is the problem: read its log. If not, look at the machine in the Google console, then at the tunnel's log (as above, with `-u cloudflared`).
- **The website itself does not open.** The machine has nothing to do with it. Look in Cloudflare, under **Workers & Pages**, at the Worker with the `name` in `deploy/wrangler.jsonc`.
- **Students are choosing right now.** Their periods stay as they are, whatever is down. A student who lost time asks the teacher, who can set a later closing time, or end the turns and seat the rest by hand.
- **The machine is broken.** Delete it, then run `bash deploy/setup.sh` and `npm run deploy`. The script fetches the tunnel's token again. No charts are lost, because they are in the database. Everyone has to sign in again.
  ```sh
  gcloud compute instances delete seats --zone=us-west1-b --project=my-seats-project
  ```

- **`terraform.tfstate` is lost.** Nothing online is affected. Before the next `setup.sh`, tell Terraform what already exists, with `terraform import` for each part. The [provider's pages](https://registry.terraform.io/providers/hashicorp/google/latest/docs) show the command at the end of each kind of resource.

## Switching the site off, or removing it

| | For a while | For good |
|---|---|---|
| What you do | Stop the machine | Remove everything, below |
| Costs | Nothing for this site: a stopped machine gives its address back, and the disk and the database cost nothing within Google's [free amounts](https://docs.cloud.google.com/free/docs/free-cloud-features) | They stop. The days before still come on the next bill |
| Charts and class lists | Stay | **Deleted.** There are no backups |
| Going back | Start the machine | For up to 30 days, and Google does not promise that everything comes back |

### For a while

Stop the machine with the first command under [Before the first real class list](#before-the-first-real-class-list), and start it with the second. The website still opens meanwhile, but says it cannot reach the server.

- Leave billing on. If you [disable it](https://docs.cloud.google.com/billing/docs/how-to/modify-project#disable_billing_for_a_project), Google may delete things in the project.
- If nobody signs in for six months and you do not change the sign-in client, Google [deletes it](https://support.google.com/cloud/answer/15549257). It sends an email 30 days before, and you can restore it for 30 days afterwards.

### Before you remove it

**Removing cannot be undone.** Steps that delete something for good are marked with ⚠️.

1. **Does anything else use the Google project?** Look through it in the console. Shutting it down deletes everything in it, not only this site. If something else is in there, follow [If the project has to stay](#if-the-project-has-to-stay) in place of step 6 below.
2. **Save what you need, while the site still runs.** Each teacher opens each of their charts and presses **Download PDF**. The PDF shows only students who have a seat. For the whole class list, press **Import or edit**, copy the text into a file, and press **Cancel**. If that button is grey, wait until the student turns are over, or press **Unlock seats** first. Deleted charts have to be restored first. The admin cannot do this for the teachers, and nothing saves all charts at once. Go on only when every teacher has said that they have what they need.
3. **Only if the site may come back in another project:** Google can [export the database](https://docs.cloud.google.com/firestore/native/docs/manage-data/export-import). People cannot read that copy; it can only be loaded into a Firestore database. It holds everything in the database, also what other apps keep there. It needs billing, a storage bucket, and permission for both, which the project's owner has. It costs one database read for each document, which here is a chart, a round of student turns or a teacher, and a little for storing and downloading the copy. Stop the machine first (step 1 below), so that this site changes nothing meanwhile. Choose your own name for the bucket, and run the commands one at a time:

   ```sh
   gcloud storage buckets create gs://my-seats-copy --location=us-west1 --uniform-bucket-level-access --public-access-prevention --project=my-seats-project
   gcloud firestore export gs://my-seats-copy/charts --database='(default)' --project=my-seats-project
   mkdir ~/seats-copy
   gcloud storage cp --recursive gs://my-seats-copy/charts ~/seats-copy --project=my-seats-project
   ```

   Stop if one of them shows an error. If the first one does, do not use that bucket, because it may be another one with other files: choose another name. Keep the downloaded folder as it is. The bucket is deleted with the project, and sooner than the rest. If the project stays, delete the bucket that you made here yourself, under **Cloud Storage → Buckets**: it holds a second copy of all names. Google usually [keeps deleted files](https://docs.cloud.google.com/storage/docs/soft-delete) for seven more days, and charges for them.

The PDFs and the export hold students' names and numbers. Keep them as safe as the class lists, outside this folder, and delete them when nobody needs them.

### Removing it

Skip what you never made. Do not use `terraform destroy`:

- If the database is in Terraform's record, it refuses with "Instance cannot be destroyed" and removes nothing. That protects the charts, and Google's own delete protection does so a second time. Do not follow its advice to switch the protection off or to use `-target`.
- If the database is not in the record, because a setup stopped before, it does not refuse, and removes the other things in it.
- The record never holds the project, the website, the sign-in and the budget, and Terraform does not put the domain's settings back.

You do not need `terraform.tfstate` for these steps, but keep it until step 8.

1. **Stop the machine**, as for a while, even if the site was never put online: `setup.sh` already started the tunnel on it. From now on nobody can use the site, and the address costs nothing.
2. **The website, in Cloudflare**, if you ever ran `npm run deploy`.
   1. Under **Workers & Pages**, open the Worker with the `name` in `deploy/wrangler.jsonc`, `seats-website`. Under **Settings → Domains & Routes**, remove `seat.example.com`.
   2. ⚠️ Delete the Worker. That cannot be undone, but `npm run deploy` can make a new one. Do it in the dashboard, where you have it open, or with the command below. Type that in your own terminal: there it asks first, but in an automated one it answers yes by itself. If you have more than one Cloudflare account, say which one, as in section 4.

      ```sh
      npx wrangler@4.177.0 delete --config deploy/wrangler.jsonc
      ```

   3. Under **SSL/TLS → Edge Certificates**, delete the certificate for `seat.example.com` if there is one. Cloudflare [leaves it behind](https://developers.cloudflare.com/workers/configuration/routing/custom-domains/#certificates), which does no harm.
3. **The server's address and the tunnel, in Cloudflare.** Never remove the domain itself.
   1. Under your domain, **DNS → Records**, delete the record `api-seat`. Its comment is "Seating chart server, made by Terraform". If `seat` is still there and leads to the Worker, delete it too. Leave all others.
   2. ⚠️ Under **Networking → Tunnels**, delete the tunnel `seats`. A deleted tunnel [cannot be restored](https://developers.cloudflare.com/cloudflare-one/faq/cloudflare-tunnels-faq/#is-it-possible-to-restore-a-deleted-tunnel), only made again. If Cloudflare says that it still has connections, make sure that the machine is stopped, and try again a few minutes later.
4. **The domain's settings and proof.**
   - If you chose `DOMAIN_SETTINGS=yes`, the [four settings](#3-domain-and-cloudflare) stay as `setup.sh` set them. If another site on the domain needs them otherwise, change them by hand; the table there says where. If you did not note the earlier values, look under **Manage Account → Audit Logs** on the day of your first `setup.sh`. Cloudflare [keeps the log](https://developers.cloudflare.com/fundamentals/account/account-security/audit-logs/) for 18 months, but the newer view shows only the last 90 days; the older one can be chosen there. It may show the earlier value. [Cloudflare's description](https://github.com/cloudflare/api-schemas) of these settings gives as defaults: Rocket Loader off, Always Online on, Always Use HTTPS off. It gives none for Bot Fight Mode.
   - If you proved the domain in Search Console (section 6) and use it for nothing else: first note the value of your TXT record, `google-site-verification=…`. Search Console [shows it](https://support.google.com/webmasters/answer/7687615) under **Settings → Users and permissions**, in the menu next to your own name, as **Ownership verification details**, and no longer once the property is gone. Then press **Remove property** in the settings, and delete [the record with exactly that value](https://support.google.com/webmasters/answer/9357768) under **DNS → Records**. Others of that kind can belong to other people or services. If you cannot tell which is yours, leave them all: they do no harm.
5. **The key for the machine.** `setup.sh` let `gcloud` add a key to your Google account, outside the project. If you use `gcloud` for no other machines, remove it now, because the command needs the project. If it finds no key, the setup never got that far:

   ```sh
   gcloud compute os-login ssh-keys remove --key-file="$HOME/.ssh/google_compute_engine.pub" --project=my-seats-project
   ```

   The key itself stays on your computer, as `google_compute_engine` and `google_compute_engine.pub` in `~/.ssh`. Delete both then.

6. ⚠️ **The Google project, with every chart and class list.** Its machine, network, server account, database and Google sign-in go with it.
   1. Note the **project number**, because the bill shows a deleted project [only by its number](https://docs.cloud.google.com/billing/docs/how-to/reports):

      ```sh
      gcloud projects describe my-seats-project --format='value(projectNumber)'
      ```

   2. In **Billing → Account management**, open the menu next to the project and choose **Disable billing**. Shutting down disconnects billing too, but [Google advises](https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects) to do this first, to avoid unexpected charges. Go straight on: without billing, Google may already delete data.
   3. Under **IAM & Admin → Settings**, check the project's name at the top, press **Shut down** and enter the project ID.

   The project stops at once. **For 30 days** its owner can restore it; see [below](#if-you-change-your-mind-within-30-days). Google says that most things come back, not all, and that some services delete sooner. **After that, nobody can bring anything back.** Google can take about [six months](https://docs.cloud.google.com/docs/security/deletion) to erase the data from its own backups too.
7. **Check that nothing is left**, below.
8. **What is still with you.**
   - Now: delete the API token in Cloudflare, under **My Profile → API Tokens**, and in your password manager. `npx wrangler@4.177.0 logout` ends Wrangler's sign-in, and `gcloud auth revoke` that of `gcloud`. Keep the last two if you use them for something else.
   - ⚠️ After the 30 days, and once the check finds nothing: delete `deploy/settings`, and in `deploy/terraform/` the file `terraform.tfstate` and every `terraform.tfstate….backup`. They are not in Git, so there is no other copy. Not earlier: they are the only list of what `setup.sh` made, and you need them if you restore the project. If you have [started again](#starting-again-afterwards) meanwhile, these files belong to the new site. Then delete only the old ones that you moved away.

### Checking that nothing is left

Right away:

- [ ] `gcloud projects describe my-seats-project` shows `DELETE_REQUESTED`
- [ ] In Cloudflare, `seats-website` is gone from **Workers & Pages**, `seats` from **Networking → Tunnels**, and `seat` and `api-seat` from **DNS → Records**
- [ ] `https://seat.example.com` and `https://api-seat.example.com/healthz` no longer open. This can take a few minutes

The charges:

- [ ] After two or three days, **Billing → Reports** shows no cost for the project after the day you shut it down. Look for its number. If the project stays, group by service instead: Compute Engine shows no cost any more, unless something else uses it. Google can take [up to two days](https://docs.cloud.google.com/billing/docs/how-to/modify-project) to report the last use
- [ ] The next bill, at the beginning of the next month, holds only the days before. A late rest can come a month later
- [ ] ⚠️ Then delete the budget under **Billing → Budgets & alerts**. It belongs to the billing account, so it can outlive the project. A deleted budget cannot be restored

The billing account itself costs nothing. Close it only if no other project uses it. Everything at Cloudflare was free, and the yearly fee for your domain goes on.

### If the project has to stay

This replaces step 6. In the Google Cloud console, delete only these, in this order:

1. ⚠️ **Compute Engine → VM instances**: `seats`. Its disk goes with it.
2. **VPC network → Firewall**: `seats-maintenance`. Then **VPC networks**: the subnet `seats`, and the network `seats`.
3. **IAM & Admin → Service Accounts**: `seats-server`. Its name can stay in the list of permissions for [up to 60 days](https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete), marked as deleted.
4. **Google Auth Platform → Clients**: this site's client. You can restore it for 30 days. The app's name and branding belong to the whole project, so leave them if another app uses them.
5. **Cloud Storage → Buckets**: the bucket that you made for the export, if you did.

Leave the services that `setup.sh` switched on; something else may need them. **The database stays, with every name in it.** It is protected against deletion on purpose, and within Google's free amount it costs nothing. If the names have to go, someone who is sure that nobody needs them can follow [Google's guide](https://docs.cloud.google.com/firestore/native/docs/manage-databases#delete-database). ⚠️ That is for good, without the 30 days, and takes what other apps keep in the same database too.

In the check, look for these names in place of `DELETE_REQUESTED`. For step 8, there are no 30 days to wait for.

### If you change your mind within 30 days

If you have [started again](#starting-again-afterwards) with a new project meanwhile, do only steps 1 to 3. They bring back the old charts in the console, not the old site. The other steps would change Terraform's record of the new site, and two sites cannot have the same addresses.

1. [Restore the project](https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects#restoring_a_project), under **Manage resources → Resources pending deletion**.
2. Connect it to the billing account again. That can take some hours to work. Google's services can take 36 hours to come back, and the sign-in client one to three days.
3. Look in the console under **Firestore** whether the charts are there. If not, stop here and ask Google. If you made an export, look under **Cloud Storage → Buckets** too: its bucket can come back with the project. Delete it if you have the download.
4. Put back what you removed: sign in with `gcloud auth login` and `npx wrangler@4.177.0 login`, make a new API token (section 3), and prove the domain again (section 6, step 2). If the machine is there but stopped, start it, because `setup.sh` has to reach it.
5. If you deleted the tunnel, tell Terraform to forget it and the server's address. This changes only its record:

   ```sh
   terraform -chdir=deploy/terraform state rm cloudflare_dns_record.seats cloudflare_zero_trust_tunnel_cloudflared_config.seats cloudflare_zero_trust_tunnel_cloudflared.seats
   ```

6. Run `bash deploy/setup.sh`. If its list wants to make or replace the database, type `no`, because the charts are not where Terraform expects them. When it is done, run `npm run deploy`.

### If the setup stopped halfway

- **First see what exists.** This shows Terraform's record of what it made, without signing in and without changing anything.

  ```sh
  terraform -chdir=deploy/terraform state list
  ```

  Look in the Google Cloud console and in Cloudflare too, even if the list is empty or it says "No state file was found". Something that was being made at the moment it stopped can be missing, and the file may be lost or in another folder. If you want to go on and something exists that is not in the list, do what [the point about a lost `terraform.tfstate`](#when-something-is-wrong) says first. For the tunnel and the address, the commands are on the [pages of Cloudflare's provider](https://registry.terraform.io/providers/cloudflare/cloudflare/latest/docs). The project, the budget, the sign-in client and the API token are never in it, because you made them by hand. Nor is the website, which exists only after `npm run deploy`.
- **To go on:** run `bash deploy/setup.sh` again, from the same folder. It keeps what exists and makes what is missing. Once it says "Done", go on in section 4 with Wrangler's sign-in and `npm run deploy`.
- **To remove it:** follow the steps above, each one, and skip only what is not there. If the machine exists, always begin by stopping it. Without a website, skip step 2. If you chose `DOMAIN_SETTINGS=yes`, look at all four settings in step 4, whatever the list says. Shut the project down even if it looks empty.

### Starting again afterwards

- **The old `terraform.tfstate`** describes the old project. With it, Terraform looks for things that are gone, and stops with an error or refuses to replace the database. So before you change anything, move `deploy/settings`, `terraform.tfstate` and its backups together into a folder of their own, outside this one. Keep that folder until the 30 days are over.
- **Google:** a project ID [can never be used again](https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects), not even by you. Start at section 1 with a new project, make a new sign-in client in it, and put both in a new `deploy/settings`. Prove the domain again only if you removed the proof.
- **Cloudflare:** the old tunnel and `api-seat` have to be gone, or `setup.sh` stops because they exist. The domain can stay as it is.

## What is secret

| What | Where it is |
|---|---|
| Signing key for teachers' sessions | Only on the machine, in `/etc/seats`. To sign everyone out, delete `jwt.key` there and run `bash deploy/setup.sh` |
| The tunnel's token | Only on the machine, in `/etc/seats`, and at Cloudflare |
| Your Cloudflare API token | In your password manager |
| Wrangler's sign-in to Cloudflare | On your own computer, outside this folder. `npx wrangler@4.177.0 logout` removes it |

The files `deploy/settings` and `terraform.tfstate` hold no secrets, but they do hold the admin's email address and your project's details. Git ignores both. A test before every commit, and again on GitHub, stops these files and anything that looks like a key or token.

There are no database backups, which cost extra. The site itself never erases anything: teachers can restore a deleted chart at any time. Someone with access to the project can still erase data in the Google Cloud console. That is also where to do it if a school or a parent asks for names to be erased.
