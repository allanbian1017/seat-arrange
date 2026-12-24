# Putting the site online

One small Google machine runs the site. Cloudflare passes visitors on to it. Expect **about US$3.65 a month**; the [plan](student-seat-choice-plan.md#monthly-cost) shows why.

You need: a Google account with a payment card, your domain on Cloudflare, and this folder on a computer with Node 24, Go, [`gcloud`](https://cloud.google.com/sdk/docs/install) and [Terraform](https://developer.hashicorp.com/terraform/install) 1.9 or later. The commands are for macOS or Linux. Allow about an hour. `seats.example.com` stands for your own address below.

## Setting up, once

### 1. Google Cloud project
1. In the [Google Cloud console](https://console.cloud.google.com/projectcreate), create a project. Note its **project ID**.
2. Under **Billing**, connect the project to a billing account. The free machine is one per billing account, so use an account that does not run one already.
3. Under **Billing → Budgets & alerts**, create a budget of $10 for this project, with email alerts. It warns you; it does not stop the spending.

### 2. Google sign-in
1. In the console, open **Google Auth Platform** and fill in the app's name and your email address. Choose **External** as the audience.
2. Add no scopes. The site asks only for the email address.
3. Under **Audience**, press **Publish app**. While it is in testing, only people you list there can sign in.
4. Under **Clients**, create a client of the type **Web application**:
   - Authorized JavaScript origin: `https://seats.example.com`
   - Authorized redirect URI: `https://seats.example.com/auth/google`
5. Note the **client ID**. The site does not use the client secret.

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
2. Decide on `DOMAIN_SETTINGS` in the next step. **Rocket Loader, Always Online and Bot Fight Mode** can break the page or stop students with a puzzle, and they work for a whole domain at once.
   - `yes` turns them off for the whole domain. Choose this if the domain has no other site, or none that needs them.
   - `no` leaves them alone, and the token does not need the last two permissions. Make sure yourself that they do not affect this address.
3. If you ever made a cache rule that says "cache everything", exclude this address from it.

The script makes the tunnel and the address. Cloudflare provides the `https` certificate by itself. If the address already exists on your domain, it stops and does not change it. It never touches other addresses, and it cannot delete or move the domain.

### 4. The machine
```sh
gcloud auth login
cp deploy/settings.example deploy/settings   # then fill in the values
bash deploy/setup.sh
npm run deploy
```

`setup.sh` first lets Terraform list what it will make: the database, network, server account and machine in Oregon, and the tunnel and address in Cloudflare. Type `yes` to go on. Then it prepares the machine. The database cannot be moved later without copying the data. If the script stops halfway, run it again; it carries on with what is missing. Google can take a few minutes to switch on its services the first time.

Everything it makes is described in [main.tf](../deploy/terraform/main.tf). Terraform notes what it made in `deploy/terraform/terraform.tfstate`, a file that Git ignores. It holds no keys or tokens, but it does describe your project, so do not share it. **Keep it**, and run `setup.sh` from the same folder each time. Without the file, Terraform stops with "already exists" errors; see below.

### 5. First visit
Open your address and sign in with the admin's Google account. At `/admin`, add the teachers' email addresses.

## Before the first real class list

- [ ] The address opens, and Google sign-in works
- [ ] It works on the school's network, on a school computer, and on an iPhone and an Android phone using mobile data
- [ ] A school-managed Google account can sign in, if teachers will use one
- [ ] Someone who is not on the list is refused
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
| Put a new version online | Commit it, then `npm run deploy`. The site stops for a few seconds. If the new version does not answer, the old one comes back by itself |
| Go back a version | `npm run deploy:back`. Saved charts stay |
| See the versions | `npm run deploy:list`. The last three are kept |
| Change the admin, the address or the client ID | Change `deploy/settings`, then `bash deploy/setup.sh`. The current admin loses that right |
| See what differs from the description | `bash deploy/setup.sh plan`. It changes nothing |
| Change something in Google Cloud or Cloudflare | Change `deploy/terraform/main.tf`, then `bash deploy/setup.sh`. Read the list before typing `yes`, above all anything marked "destroyed" or "replaced" |
| Replace the tunnel's token | Refresh it in Cloudflare, then `bash deploy/setup.sh`. It fetches the new one |
| Read the server's log | `gcloud compute ssh seats --zone=us-west1-b --tunnel-through-iap --project=my-seats-project --command='sudo journalctl -u seats -n 100'` |

Security updates install by themselves. If one needs a restart, that happens at 04:00 Taiwan time.

## When something is wrong

- **The address shows a Cloudflare error.** Check in Cloudflare that the tunnel is "healthy". If it is, the server is the problem: read its log. If not, look at the machine in the Google console, then at the tunnel's log (as above, with `-u cloudflared`).
- **Students are choosing right now.** Their periods stop while the machine is down, and go on afterwards with a full period for the interrupted student. If only Cloudflare or the internet has trouble, periods keep running. The teacher can end the turns and seat the rest by hand.
- **The machine is broken.** Delete it, then run `bash deploy/setup.sh` and `npm run deploy`. The script fetches the tunnel's token again. No charts are lost, because they are in the database. Everyone has to sign in again.
  ```sh
  gcloud compute instances delete seats --zone=us-west1-b --project=my-seats-project
  ```

- **`terraform.tfstate` is lost.** Nothing online is affected. Before the next `setup.sh`, tell Terraform what already exists, with `terraform import` for each part. The [provider's pages](https://registry.terraform.io/providers/hashicorp/google/latest/docs) show the command at the end of each kind of resource.

## Switching the site off

- **For a while:** stop the machine, as above. Its address then costs nothing, and the charts stay. The hourly clean-up also stops, so deleted charts and old codes are erased only after the next start.
- **For good:** delete the project in the Google Cloud console, under **IAM & Admin → Settings → Shut down**. That deletes every chart and class list, after 30 days in which you can change your mind. Then delete the tunnel, its address and the API token in Cloudflare.

## What is secret

| What | Where it is |
|---|---|
| Signing key for teachers' sessions | Only on the machine, in `/etc/seats`. To sign everyone out, delete `jwt.key` there and run `bash deploy/setup.sh` |
| The tunnel's token | Only on the machine, in `/etc/seats`, and at Cloudflare |
| Your Cloudflare API token | In your password manager |

The files `deploy/settings` and `terraform.tfstate` hold no secrets, but they do hold the admin's email address and your project's details. Git ignores both. A test before every commit, and again on GitHub, stops these files and anything that looks like a key or token.

There are no database backups. They would keep deleted student data for longer than promised. Teachers can restore a deleted chart for 30 days.
