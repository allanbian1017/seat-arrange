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
database_exists() { gc firestore databases list --format='value(name)' | sed -n 's|.*/databases/(default)$|(default)|p'; }
in_record() { grep -qxF "$1" <<<"$record"; }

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

record=$(tf state list)
others=$(tf show -json | lines "(answer.values?.root_module?.resources ?? []).filter(({ mode, type, values }) => mode === 'managed' && (
  (type.startsWith('google_') && (values.project ?? args[0]) !== args[0]) ||
  (type.startsWith('cloudflare_') && ((values.account_id ?? args[1]) !== args[1] || (values.zone_id ?? args[2]) !== args[2])) ||
  (type === 'cloudflare_dns_record' && values.name !== args[3]))).map((one) => one.address)" "$PROJECT" "$account" "$zone" "${API_ORIGIN#https://}")
[ -z "$others" ] || stop "Terraform's record does not fit deploy/settings. PROJECT, DOMAIN and API_ORIGIN have to be as they were when setup.sh last ran. These do not fit:
$others"

addresses=$(website_addresses)
worker_there=$(worker_exists)
case $addresses in
  "$WEB_HOST $worker") ;;
  '') [ -z "$worker_there" ] || stop "The Worker $worker at Cloudflare has no address, so this cannot know whether it is this site's. If it is, delete it under Workers & Pages. If not, change the name in deploy/wrangler.jsonc. Then run this again." ;;
  *) stop "This site has only the address $WEB_HOST and the Worker $worker, but Cloudflare says that these belong together:
$addresses
One of them may be another website's. Look at them under Workers & Pages. If an address of this site is out of date, remove it there. If WEB_ORIGIN or the name in deploy/wrangler.jsonc is wrong, correct it." ;;
esac

services=$(gc services list --enabled --format='value(config.name)')
database=''
if in_record google_firestore_database.charts; then database=$(database_exists); fi
if [ -n "$database" ]; then
  others=$(ask "$GOOGLE_OAUTH_ACCESS_TOKEN" POST "https://firestore.googleapis.com/v1/projects/$PROJECT/databases/(default)/documents:listCollectionIds" \
    -H "x-goog-user-project: $PROJECT" -H 'content-type: application/json' -d '{"pageSize":300}' |
    lines "(answer.collectionIds ?? []).filter((name) => !['charts', 'rounds', 'teachers'].includes(name))")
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
trap '[ $? = 0 ] || echo "Stopped while $step. Run bash deploy/remove.sh again to continue with what is left." >&2' EXIT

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
left() {
  if google_has compute; then
    for kind in instances disks networks; do gc compute $kind list --filter="name=$MACHINE" --format='value(name)' | sed "s/^/  Google Cloud, Compute Engine, $kind: /"; done
  fi
  if google_has iam; then gc iam service-accounts list --filter="email=seats-server@$PROJECT.iam.gserviceaccount.com" --format='value(email)' | sed 's/^/  Google Cloud, service account: /'; fi
  if google_has firestore; then database_exists | sed 's/^/  Google Cloud, Firestore database: /'; fi
  cloudflare GET "accounts/$account/cfd_tunnel?name=seats&is_deleted=false" | lines 'answer.result.map((one) => "  Cloudflare, tunnel: " + one.name)'
  for host in "$WEB_HOST" "${API_ORIGIN#https://}"; do
    cloudflare GET "zones/$zone/dns_records?name=$host" | lines 'answer.result.map((one) => "  Cloudflare, DNS record: " + one.name)'
  done
  worker_exists | sed 's/^/  Cloudflare, Worker: /'
  website_addresses | sed 's/^/  Cloudflare, address of a Worker: /'
}
for try in 1 2 3 4 5 6; do
  rest=$(set -euo pipefail; left)
  [ -n "$rest" ] || break
  if [ "$try" = 6 ]; then
    trap - EXIT
    echo "Still left (run bash deploy/remove.sh again to continue, or delete by hand if it was not in Terraform's record):
$rest" >&2
    exit 1
  fi
  sleep 10
done
echo
echo "Everything is gone; the Google project, Google sign-in, budget, API token, and domain $DOMAIN (with its settings) stay and cost nothing, and you can run setup.sh again in five minutes."
