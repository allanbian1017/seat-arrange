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

| | What happens | Costs | Charts and class lists |
|---|---|---|---|
| [Stop the machine](#for-a-while) | The site is off until you start it again | Nothing within Google's [free amounts](https://docs.cloud.google.com/free/docs/free-cloud-features): a stopped machine gives its address back | Stay |
| [Remove everything, keep the project](#remove-everything-keep-the-project) | The project is as good as new, and you can set the site up in it again | They stop | **Gone for good.** There are no backups |
| [Remove the project as well](#remove-the-project-as-well) | Nothing is left at Google | They stop | **Gone for good** |

### For a while

Stop the machine with the first command under [Before the first real class list](#before-the-first-real-class-list), and start it with the second. The website still opens meanwhile, but says it cannot reach the server. Leave billing on: without it, Google [may delete things](https://docs.cloud.google.com/billing/docs/how-to/modify-project#disable_billing_for_a_project) in the project. If nobody signs in for six months, Google [deletes the sign-in client](https://support.google.com/cloud/answer/15549257); it sends an email 30 days before.

### Save the charts first

While the site still runs, each teacher opens each of their charts and presses **Download PDF**. The PDF shows only students who have a seat. For the whole class list, press **Import or edit**, copy the text into a file, and press **Cancel**. If that button is grey, wait until the student turns are over, or press **Unlock seats** first. Deleted charts have to be restored first. The admin cannot do this for the teachers.

Google can also [export the database](https://docs.cloud.google.com/firestore/native/docs/manage-data/export-import) into a storage bucket. People cannot read that copy; it can only be loaded into a Firestore database again. If you make one, download it and delete the bucket afterwards, because it is not part of the steps below. Both kinds of copy hold students' names, so keep them as safe as the class lists.

### Remove everything, keep the project

Do this from top to bottom. It also works for a setup that stopped halfway: if a command says that something was not found, go on with the next one. If it offers to switch on a service, answer no and go on. At any other error, stop and solve that first.

**If other apps use this project**, leave out step 3, because they share that database. Under **Firestore → Data**, delete only the collections `charts`, `rounds` and `teachers` instead, if they are this site's. The other steps touch only this site's things, but the lists in step 6 also show those of the other apps, and the plan there says 6 fewer. Because the database stays, a new setup of this site then needs another project.

**1. Get ready.** Open a terminal in the folder from which you ran `setup.sh`. Sign in with `gcloud auth login` if you signed out. Then load your settings, and check that the project shown is the one you mean:

```sh
. deploy/settings
echo "$PROJECT"
```

Use this one terminal window for all steps. In a new one, load the settings again; without them, the commands stop with an error and do nothing.

**2. ⚠️ The machine, network and server account.** Run these one at a time. Most ask before they delete.

```sh
gcloud compute os-login ssh-keys remove --key-file="$HOME/.ssh/google_compute_engine.pub" --project="${PROJECT:?}"
gcloud compute instances delete seats --zone=us-west1-b --project="${PROJECT:?}"
gcloud compute firewall-rules delete seats-maintenance --project="${PROJECT:?}"
gcloud compute networks subnets delete seats --region=us-west1 --project="${PROJECT:?}"
gcloud compute networks delete seats --project="${PROJECT:?}"
gcloud projects remove-iam-policy-binding "${PROJECT:?}" --member="serviceAccount:seats-server@${PROJECT:?}.iam.gserviceaccount.com" --role=roles/datastore.user
gcloud iam service-accounts delete "seats-server@${PROJECT:?}.iam.gserviceaccount.com" --project="${PROJECT:?}"
```

The first one removes the machine's key from your Google account. Leave it out if you use `gcloud` for other machines too. The disk goes with the machine. If the server account is already gone, the last one says "permission denied" instead of "not found".

**3. ⚠️ The database, with every chart, class list and teacher. Nobody can bring them back.** It is protected against deletion, so the first command switches that off. The second one deletes it.

```sh
gcloud firestore databases update --database='(default)' --no-delete-protection --project="${PROJECT:?}"
gcloud firestore databases delete --database='(default)' --project="${PROJECT:?}"
```

**4. ⚠️ The website, in Cloudflare.** Skip this if you never ran `npm run deploy`.

1. Under **Workers & Pages**, open the Worker with the `name` in `deploy/wrangler.jsonc`, `seats-website`. Under **Settings → Domains & Routes**, remove the website's address.
2. Delete the Worker, there or with this command. Type it yourself: in an automated terminal it answers its own question with yes. If you have more than one Cloudflare account, say which one, as in section 4.

   ```sh
   npx wrangler@4.177.0 delete --config deploy/wrangler.jsonc
   ```

3. Under your domain, **SSL/TLS → Edge Certificates**, delete the certificate for exactly the website's address, if there is one. Cloudflare [leaves it behind](https://developers.cloudflare.com/workers/configuration/routing/custom-domains/#certificates).

**5. ⚠️ The server's address and the tunnel, in Cloudflare.** Never remove the domain itself.

1. Under your domain, **DNS → Records**, delete the record of the server's address. Its comment is "Seating chart server, made by Terraform". If the website's address is still there, delete that too. Leave all others.
2. Under **Networking → Tunnels**, delete the tunnel `seats`. That [cannot be undone](https://developers.cloudflare.com/cloudflare-one/faq/cloudflare-tunnels-faq/#is-it-possible-to-restore-a-deleted-tunnel). It works only once the machine is gone; if Cloudflare says that the tunnel still has connections, try again a few minutes later.

**6. Check that nothing is left.** These commands only read:

```sh
gcloud compute instances list --project="${PROJECT:?}"
gcloud compute disks list --project="${PROJECT:?}"
gcloud compute networks list --project="${PROJECT:?}"
gcloud iam service-accounts list --project="${PROJECT:?}"
gcloud firestore databases list --project="${PROJECT:?}"
dig +short "${WEB_ORIGIN#https://}" "${API_ORIGIN#https://}"
npx wrangler@4.177.0 deployments list --config deploy/wrangler.jsonc
bash deploy/setup.sh plan
```

| Command | When everything is gone |
|---|---|
| `instances`, `disks`, `databases` | Nothing |
| `networks` | Nothing or only `default`, which Google puts into every new project |
| `service-accounts` | Nothing or only the "Compute Engine default service account", which Google made |
| `dig` | Nothing. It can take a few minutes. If a record `*` covers your whole domain, there is an answer all the same |
| `wrangler` | An error that the Worker does not exist |
| `setup.sh plan` | It asks for the API token, changes nothing, and ends with `Plan: 15 to add, 0 to change, 0 to destroy` |

The last one checks everything that Terraform made. Its list shows what is gone, so a part that is **not** in the list still exists. The 15 are the machine, the network with its subnetwork and firewall rule, the server account and its role, the database and five settings of it, the tunnel and its configuration, and the server's address.

- `13 to add`: if only the tunnel and its configuration are not in the list, Cloudflare still remembers the deleted tunnel. Make sure that it is gone from **Networking → Tunnels**.
- More than 15: Terraform's record is incomplete, for example because the setup stopped halfway. Then go by the other checks, and look for the tunnel and the server's address in Cloudflare yourself.

After two or three days, **Billing → Reports** shows no new cost for the project. The days before come on the next bill, or the one after.

**7. Put Terraform's old record away.** Do this only after step 6. It describes things that are gone, and a new setup must not find it:

```sh
mkdir ~/seats-old-record
mv deploy/terraform/terraform.tfstate* ~/seats-old-record/
```

Once step 6 shows that nothing is left, you do not need it any more and can delete that folder.

**What stays, and why**

| What | Why it does no harm |
|---|---|
| The six services that `setup.sh` switched on | Switched on, they cost nothing. A new setup needs them |
| The network `default`, the "Compute Engine default service account" and permissions of Google's own accounts | Google made them, not this site. They cost nothing |
| The Google sign-in with its client ID, and the budget | You made them by hand, and a new setup uses them again |
| The proof of the domain in Search Console, and its TXT record | The same |
| The API token, and the sign-ins of `gcloud` and Wrangler | The same. If you do not go on, see [below](#remove-the-project-as-well) |
| With `DOMAIN_SETTINGS=yes`: the [four settings](#3-domain-and-cloudflare) of your domain | They stay as `setup.sh` set them. If another site needs them otherwise, change them by hand; section 3 says where |

For the four settings, if you did not note the earlier values: **Manage Account → Audit Logs** in Cloudflare may still show them, on the day of your first `setup.sh`. It [keeps 18 months](https://developers.cloudflare.com/fundamentals/account/account-security/audit-logs/), but the newer view shows only 90 days. [Cloudflare's description](https://github.com/cloudflare/api-schemas) names as defaults Rocket Loader off, Always Online on and Always Use HTTPS off, and none for Bot Fight Mode.

### Set it up again in the same project

1. Wait at least five minutes after deleting the database. Google does not give out [its name](https://docs.cloud.google.com/firestore/native/docs/manage-databases#delete-database) again before. If `setup.sh` says that another name is still taken, wait a few minutes too.
2. Make sure that `deploy/terraform/` has no `terraform.tfstate`. With the old one, Terraform can go on using the deleted tunnel, and the server cannot be reached.
3. Go on with [section 4](#4-putting-it-online). `deploy/settings` stays as it is. In another folder, copy that file there first.

Then add the teachers again at `/admin`. If `setup.sh` still stops after waiting because something already exists, that part was not deleted: go back to its step, and run `setup.sh` again.

### Remove the project as well

Only if nothing else uses the project. First do all the steps above. To keep 30 days for changing your mind, leave out step 3: the database then goes with the project, and Google can [usually restore](https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects) both within that time.

1. Note the project number, because the bill shows a deleted project [only by its number](https://docs.cloud.google.com/billing/docs/how-to/reports): `gcloud projects describe my-seats-project --format='value(projectNumber)'`
2. In the Google Cloud console, under **Billing → Account management**, open the menu next to the project and choose **Disable billing**. Google advises to do this before shutting down.
3. ⚠️ Under **IAM & Admin → Settings**, check the project's name at the top, press **Shut down** and enter the project ID. Its sign-in client goes with it. The ID can never be used again, so a new setup needs a new project and a new client.
4. ⚠️ After the last bill, delete the budget under **Billing → Budgets & alerts**. It belongs to the billing account, not to the project.
5. If you use them for nothing else: delete the API token in Cloudflare under **My Profile → API Tokens**, and sign out with `npx wrangler@4.177.0 logout` and `gcloud auth revoke`. On your computer, delete `deploy/settings`, and `google_compute_engine` and `google_compute_engine.pub` in `~/.ssh`.
6. If you proved the domain in Search Console and use that for nothing else: first note your own TXT value there, under **Settings → Users and permissions**, in the menu next to your name, as [Ownership verification details](https://support.google.com/webmasters/answer/7687615). Then press **Remove property**, and delete the record with exactly that value under **DNS → Records**. If you cannot tell which is yours, leave them all.

Google can take about [six months](https://docs.cloud.google.com/docs/security/deletion) to erase the data from its own backups too.

### If the setup stopped halfway

Run `bash deploy/setup.sh` again, from the same folder. It keeps what exists and makes what is missing. To begin from nothing instead, [remove everything](#remove-everything-keep-the-project) and [set it up again](#set-it-up-again-in-the-same-project). `terraform -chdir=deploy/terraform state list` shows what Terraform made, but something it was just making can be missing there.

**Do not use `terraform destroy`.** While the database exists, it refuses to remove anything. Without the database, it removes the rest, but not the website, and it needs values that only `setup.sh` gives it.

## What is secret

| What | Where it is |
|---|---|
| Signing key for teachers' sessions | Only on the machine, in `/etc/seats`. To sign everyone out, delete `jwt.key` there and run `bash deploy/setup.sh` |
| The tunnel's token | Only on the machine, in `/etc/seats`, and at Cloudflare |
| Your Cloudflare API token | In your password manager |
| Wrangler's sign-in to Cloudflare | On your own computer, outside this folder. `npx wrangler@4.177.0 logout` removes it |

The files `deploy/settings` and `terraform.tfstate` hold no secrets, but they do hold the admin's email address and your project's details. Git ignores both. A test before every commit, and again on GitHub, stops these files and anything that looks like a key or token.

There are no database backups, which cost extra. The site itself never erases anything: teachers can restore a deleted chart at any time. Someone with access to the project can still erase data in the Google Cloud console. That is also where to do it if a school or a parent asks for names to be erased.
