#!/usr/bin/env bash
# Deletes everything that setup.sh and deploy.sh made, with the database and every chart in it. The Google project and the
# domain stay, and setup.sh can start again from nothing. If it stops halfway, run it again.
#   bash deploy/remove.sh        checks ownership, asks for the project ID, and deletes everything
# It deletes only what Terraform's record holds, and the website at WEB_ORIGIN. Why it works like this: docs/adr/0050.
. "$(dirname "$0")/common.sh"

stop() { echo "Nothing was deleted. $1" >&2; exit 1; }
[ $# = 0 ] || stop "This command takes no options."
if [ ! -t 0 ] || [ ! -t 1 ]; then stop "Run this in a terminal, without |, < or >, so that it can ask you."; fi
[ -s deploy/terraform/terraform.tfstate ] ||
  stop "deploy/terraform/terraform.tfstate is not here, so this cannot know what belongs to the site. Run it in the folder that setup.sh ran in. If that file is lost, see \"When something is wrong\" in docs/infra-setup-guide.md."

# The tokens go to curl through a pipe, so that they are in no file, and not in the list of running programs either.
ask() { # token, method, address, more for curl
  local token=$1 method=$2 address=$3
  shift 3
  printf 'header = "Authorization: Bearer %s"\n' "$token" | curl -fsS --config - -X "$method" "$@" "$address"
}
cloudflare() { ask "$CLOUDFLARE_API_TOKEN" "$1" "https://api.cloudflare.com/client/v4/$2"; }
workers() { ask "$workers_token" "$1" "https://api.cloudflare.com/client/v4/accounts/$account/workers/$2"; } # with Wrangler's sign-in, as deploy.sh
# Unset CLOUDFLARE_API_TOKEN so Wrangler uses its own OAuth sign-in, not Terraform's token (which may not touch Workers).
wrangler_oauth() { (unset CLOUDFLARE_API_TOKEN; CI=false npx --yes "$WRANGLER" "$@"); }
# Prints a list out of an answer, one line for each. $1 is a JS expression on `answer` and `args`.
lines() {
  local expr=$1
  shift
  node -e "const args = process.argv.slice(1); const answer = JSON.parse(require('fs').readFileSync(0, 'utf8') || 'null'); if (!answer) process.exit(1); for (const line of ($expr)) console.log(line);" -- "$@"
}

worker=$(sed -n 's/^[[:space:]]*"name":[[:space:]]*"\([^"]*\)".*/\1/p' deploy/wrangler.jsonc)
[ -n "$worker" ] || stop "There is no name in deploy/wrangler.jsonc."
website_addresses() { # which address leads to our Worker, and which Worker is at our address
  workers GET domains | lines 'answer.result.filter((one) => one.service === args[0] || one.hostname === args[1]).map((one) => one.hostname + " " + one.service)' "$worker" "$WEB_HOST"
}
worker_exists() { workers GET scripts | lines 'answer.result.filter((one) => one.id === args[0]).map((one) => one.id)' "$worker"; }
google_has() { grep -qxF "$1.googleapis.com" <<<"$services"; }
in_record() { grep -qxF "$1" <<<"$record"; }
# Only HTTP 404 or a Database with deleteTime means gone; any other HTTP status or incomplete JSON stops the script.
database_exists() {
  local out status body
  out=$(printf 'header = "Authorization: Bearer %s"\n' "$GOOGLE_OAUTH_ACCESS_TOKEN" |
    curl -sS --config - -H "x-goog-user-project: $PROJECT" -w '\n%{http_code}' \
      "https://firestore.googleapis.com/v1/projects/$PROJECT/databases/(default)")
  status=${out##*$'\n'}
  body=${out%$'\n'*}
  case $status in
    404) return 0 ;;
    200) node -e '
      const db = JSON.parse(require("fs").readFileSync(0, "utf8"));
      if (!db || typeof db.name !== "string" || !db.name.endsWith("/databases/(default)")) process.exit(1);
      if (!db.deleteTime) console.log("(default)");
    ' <<<"$body" ;;
    *) echo "Could not check Firestore database (HTTP $status)." >&2; return 1 ;;
  esac
}
left() {
  if google_has compute; then
    for kind in instances disks; do gc compute $kind list --filter="name=$MACHINE" --zones="$ZONE" --format='value(name)' | sed "s/^/  Google Cloud, Compute Engine, $kind: /"; done
    gc compute networks list --filter="name=$MACHINE" --format='value(name)' | sed 's/^/  Google Cloud, Compute Engine, networks: /'
  fi
  if google_has iam; then gc iam service-accounts list --filter="email=seats-server@$PROJECT.iam.gserviceaccount.com" --format='value(email)' | sed 's/^/  Google Cloud, service account: /'; fi
  if google_has firestore; then database_exists | sed 's/^/  Google Cloud, Firestore database: /'; fi
  cloudflare GET "accounts/$account/cfd_tunnel?name=seats&is_deleted=false" | lines 'answer.result.map((one) => "  Cloudflare, tunnel: " + one.name)'
  for host in "$WEB_HOST" "${API_ORIGIN#https://}"; do
    cloudflare GET "zones/$zone/dns_records?name=$host" | lines 'answer.result.filter((one) => ["A", "AAAA", "CNAME"].includes(one.type)).map((one) => "  Cloudflare, DNS record: " + one.name)'
  done
  worker_exists | sed 's/^/  Cloudflare, Worker: /'
  website_addresses | sed 's/^/  Cloudflare, address of a Worker: /'
}
all_gone="Everything is gone; the Google project and its switched-on services, Google sign-in, budget, gcloud's SSH key, Cloudflare API token, and $DOMAIN (with its settings and maybe a certificate for $WEB_HOST) stay, and you can run setup.sh again in about five minutes."

echo "== Looking at what is there. Nothing is deleted yet"
if ! gc auth print-access-token >/dev/null 2>&1; then
  echo "== Signing in to Google Cloud"
  gcloud auth login || stop "Google Cloud sign-in did not finish."
fi
if ! wrangler_oauth whoami --json >/dev/null 2>&1; then
  echo "== Signing in to Cloudflare"
  wrangler_oauth login || stop "Cloudflare sign-in did not finish."
fi
workers_token=$(wrangler_oauth auth token --json | lines '[answer.token].filter(Boolean)')
[ -n "$workers_token" ] || stop "Could not get a Cloudflare sign-in from Wrangler."
prepare_terraform
found=$(cloudflare GET "zones?name=$DOMAIN" | lines 'answer.result.map((one) => one.id + " " + one.account.id)')
read -r zone account <<<"$found"
[ -n "$account" ] || stop "The Cloudflare API token cannot see $DOMAIN."

record=$(tf state list | sed '/^data\./d')
services=$(gc services list --enabled --format='value(config.name)')
if [ -z "$record" ]; then
  rest=$(set -euo pipefail; left)
  if [ -n "$rest" ]; then
    echo "This folder's Terraform record is empty, so nothing was deleted. What follows may belong to a newer setup:
$rest" >&2
    exit 1
  fi
  echo
  echo "$all_gone"
  exit 0
fi

plan=$(mktemp)
trap 'rm -f "$plan"' EXIT
tf plan -refresh-only -input=false -out="$plan" >/dev/null || stop "Could not compare Terraform's record with Google Cloud and Cloudflare."
tf show -json "$plan" | node -e '
  const fs = require("fs");
  const [project, account, zone, host, recordText] = process.argv.slice(1);
  const plan = JSON.parse(fs.readFileSync(0, "utf8") || "null");
  if (!plan) process.exit(1);
  const fail = (msg, list) => { console.error("Nothing was deleted. " + msg + (list?.length ? "\n" + list.join("\n") : "")); process.exit(1); };
  const root = plan.prior_state?.values?.root_module ?? {};
  const recorded = recordText.split("\n").filter(Boolean);
  const mods = [...(root.child_modules ?? []).map((m) => m.address), ...recorded.filter((a) => a.startsWith("module."))];
  if (mods.length) fail("Terraform\x27s record holds modules that deploy/terraform/main.tf does not describe:", [...new Set(mods)]);
  const managed = (root.resources ?? []).filter((r) => r.mode === "managed");
  const known = new Set([...fs.readFileSync("deploy/terraform/main.tf", "utf8").matchAll(/^\s*resource\s+"([^"]+)"\s+"([^"]+)"\s*\{/gm)].map((m) => `${m[1]}.${m[2]}`));
  const unknown = [...new Set([...recorded, ...managed.map((r) => r.address)].filter((a) => !known.has(a.replace(/\[.*$/, ""))))];
  if (unknown.length) fail("Terraform\x27s record holds resources that deploy/terraform/main.tf does not describe:", unknown);
  const driftBefore = (plan.resource_drift ?? []).filter((r) => r.mode === "managed" && r.change?.before).map((r) => ({ type: r.type, address: r.address, values: r.change.before }));
  const wrong = [...new Set([...managed, ...driftBefore].filter(({ type, values = {} }) =>
    (type.startsWith("google_") && (values.project ?? project) !== project) ||
    (type === "google_firestore_database" && values.name !== "(default)") ||
    (type.startsWith("cloudflare_") && ((values.account_id ?? account) !== account || (values.zone_id ?? zone) !== zone)) ||
    (type === "cloudflare_dns_record" && values.name !== host)).map((r) => r.address))];
  if (wrong.length) fail("Terraform\x27s record does not fit deploy/settings. PROJECT, DOMAIN and API_ORIGIN have to be as they were when setup.sh last ran:", wrong);
  const ids = ["uid", "unique_id", "instance_id", "network_id", "subnetwork_id", "firewall_id"];
  const changed = (plan.resource_drift ?? []).filter(({ mode, type, change }) => {
    if (mode !== "managed" || !change?.before || !change?.after) return false;
    const fields = type === "cloudflare_dns_record" ? [...ids, "name", "content"] : ids;
    return fields.some((f) => (change.before[f] ?? null) !== (change.after[f] ?? null));
  }).map((r) => r.address);
  if (changed.length) fail("These were replaced or changed outside this setup, so check them in Google Cloud or Cloudflare before removing them:", changed);
  const extraDisk = managed.filter((r) => r.type === "google_compute_instance" && (r.values?.attached_disk ?? []).length > 0).map((r) => r.address);
  if (extraDisk.length) fail("The machine has another disk attached, which Google may delete with it; detach it in Compute Engine first:", extraDisk);
  const otherHosts = managed.filter((r) => r.type === "cloudflare_zero_trust_tunnel_cloudflared_config")
    .flatMap((r) => (r.values?.config?.ingress ?? []).map((i) => i.hostname).filter((h) => h && h !== host).map((h) => `${r.address} (${h})`));
  if (otherHosts.length) fail("The Cloudflare tunnel also serves another hostname, so another app may use it; check the tunnel in Cloudflare first:", otherHosts);
' -- "$PROJECT" "$account" "$zone" "${API_ORIGIN#https://}" "$record"
rm -f "$plan"
trap - EXIT

addresses=$(website_addresses)
worker_there=$(worker_exists)
case $addresses in
  "$WEB_HOST $worker") in_record cloudflare_zero_trust_tunnel_cloudflared.seats ||
    stop "The Worker $worker at $WEB_HOST is in Cloudflare, but Terraform's record has no tunnel for this site; check Workers & Pages before removing it." ;;
  '') [ -z "$worker_there" ] || stop "The Worker $worker at Cloudflare has no address; delete it under Workers & Pages if it is ours, or rename it in deploy/wrangler.jsonc." ;;
  *) stop "Cloudflare pairs $WEB_HOST or $worker differently than deploy/settings and deploy/wrangler.jsonc; check Workers & Pages or fix those files:
$addresses" ;;
esac

database=''
if in_record google_firestore_database.charts; then database=$(database_exists); fi
if [ -n "$database" ]; then
  others=$(ask "$GOOGLE_OAUTH_ACCESS_TOKEN" POST "https://firestore.googleapis.com/v1/projects/$PROJECT/databases/(default)/documents:listCollectionIds" \
    -H "x-goog-user-project: $PROJECT" -H 'content-type: application/json' -d '{"pageSize":300}' |
    lines "[...(answer.collectionIds ?? []).filter((name) => !['charts', 'rounds', 'teachers'].includes(name)), ...(answer.nextPageToken ? ['(more collections not listed)'] : [])]")
  [ -z "$others" ] || stop "The database also holds something that is not this site's, and it can only be deleted as a whole:
$others"
fi

cat <<END

This deletes for good, and there is no backup:
  - every chart, class list and teacher in the project $PROJECT
  - the website $WEB_ORIGIN and the server $API_ORIGIN, with everything setup.sh made for them
The Google project and the domain $DOMAIN stay.
END
read -r -p "To delete all this, type the project ID: " answer || true
[ "$answer" = "$PROJECT" ] || stop "That is not the project ID."
step="removing the site"
stopped() {
  echo "Stopped while $step. Run bash deploy/remove.sh again to continue with what is left." >&2
  [ "$step" != "deleting the database" ] || echo "The database's delete protection may be off; running bash deploy/setup.sh turns it on again." >&2
}
trap '[ $? = 0 ] || stopped' EXIT

if in_record google_compute_instance.seats; then
  step="stopping the machine"
  echo "== Stopping the machine" # Cloudflare deletes a tunnel only when nothing uses it
  running=$(gc compute instances list --filter="name=$MACHINE" --zones="$ZONE" --format='value(name)')
  [ -z "$running" ] || gc compute instances stop "$MACHINE" --zone="$ZONE"
fi

step="removing the website"
echo "== Website"
# The Worker goes before its address, because the address is what shows that the Worker is ours.
if [ -n "$worker_there" ]; then workers DELETE "scripts/$worker" >/dev/null; fi
address=$(workers GET domains | lines 'answer.result.filter((one) => one.service === args[0] && one.hostname === args[1]).map((one) => one.id)' "$worker" "$WEB_HOST")
[ -z "$address" ] || workers DELETE "domains/$address" >/dev/null

if in_record google_firestore_database.charts; then
  step="deleting the database"
  echo "== Database"
  if [ -n "$database" ]; then
    gc firestore databases update --database='(default)' --no-delete-protection >/dev/null
    gc firestore databases delete --database='(default)' >/dev/null
    # Google answers before the database is gone. Terraform may only forget it afterwards, or a second run would leave it.
    for try in $(seq 1 60); do
      database=$(database_exists)
      [ -n "$database" ] || break
      [ "$try" != 60 ] || { echo "Google is still deleting the database." >&2; exit 1; }
      sleep 5
    done
  fi
  # main.tf lets Terraform never delete the database, so it has to forget it.
  forget=(google_firestore_database.charts)
  ! grep -qF 'google_firestore_field.not_indexed' <<<"$record" || forget+=(google_firestore_field.not_indexed)
  tf state rm "${forget[@]}" >/dev/null
fi

step="destroying the rest"
echo "== Everything else"
tf destroy -input=false -auto-approve

step="checking what is left"
echo "== Checking that nothing is left"
for try in 1 2 3 4 5 6; do
  rest=$(set -euo pipefail; left)
  [ -n "$rest" ] || break
  if [ "$try" = 6 ]; then
    trap - EXIT
    echo "Still left (run bash deploy/remove.sh again to continue; what is not from this site can stay):
$rest" >&2
    exit 1
  fi
  sleep 10
done
echo
echo "$all_gone"
