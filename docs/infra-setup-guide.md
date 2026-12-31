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

**For a while:** stop the machine with the first command under [Before the first real class list](#before-the-first-real-class-list), and start it with the second. The website still opens meanwhile, but says it cannot reach the server.

**For good:**

1. ⚠️ Save what you still need, because **every chart and class list is deleted, and there is no backup**. Each teacher opens their charts and presses **Download PDF**. For a whole class list, they press **Import or edit** and copy the text.
2. In the folder where you ran `setup.sh`:

   ```sh
   bash deploy/remove.sh
   ```

   It shows what it will delete, and starts only when you type the project ID. It deletes the website, the server and the database, and checks that nothing is left. If it stops halfway, run it again.

**What stays:** the Google project, the Google sign-in and the budget from sections 1 and 2, the API token, and your domain. They cost nothing. With `DOMAIN_SETTINGS=yes`, the four settings of your domain also stay as `setup.sh` set them; [section 3](#3-domain-and-cloudflare) says where to change them.

**To set the site up again** in the same project, wait five minutes, then do [section 4](#4-putting-it-online) with the same `deploy/settings`. The teachers have to be added again.

**To delete the project too,** run `remove.sh` first. Then press **Shut down** under **IAM & Admin → Settings** in the Google Cloud console, and delete the budget. ⚠️ Everything else in the project goes with it, and its ID can never be used again.

## What is secret

| What | Where it is |
|---|---|
| Signing key for teachers' sessions | Only on the machine, in `/etc/seats`. To sign everyone out, delete `jwt.key` there and run `bash deploy/setup.sh` |
| The tunnel's token | Only on the machine, in `/etc/seats`, and at Cloudflare |
| Your Cloudflare API token | In your password manager |
| Wrangler's sign-in to Cloudflare | On your own computer, outside this folder. `npx wrangler@4.177.0 logout` removes it |

The files `deploy/settings` and `terraform.tfstate` hold no secrets, but they do hold the admin's email address and your project's details. Git ignores both. A test before every commit, and again on GitHub, stops these files and anything that looks like a key or token.

There are no database backups, which cost extra. The site itself never erases anything: teachers can restore a deleted chart at any time. Someone with access to the project can still erase data in the Google Cloud console. That is also where to do it if a school or a parent asks for names to be erased.
