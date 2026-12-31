#!/usr/bin/env bash
# Deletes everything that setup.sh and deploy.sh made, with the database and every chart in it. The Google project and the
# domain stay, and setup.sh can start again from nothing. If it stops halfway, run it again.
#   bash deploy/remove.sh        shows what goes, and asks for the project ID before it deletes anything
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
# Prints a list out of an answer, one line for each. $1 says where in the answer.
lines() { node -e "const answer = JSON.parse(require('fs').readFileSync(0, 'utf8') || 'null'); if (!answer) process.exit(1); for (const line of $1) console.log(line);"; }

worker=$(sed -n 's/^  "name": "\(.*\)",$/\1/p' deploy/wrangler.jsonc)
[ -n "$worker" ] || stop "There is no name in deploy/wrangler.jsonc."
website_addresses() { # which address leads to our Worker, and which Worker is at our address
  workers GET domains | lines "answer.result.filter((one) => one.service === '$worker' || one.hostname === '$WEB_HOST').map((one) => one.hostname + ' ' + one.service)"
}
worker_exists() { workers GET scripts | lines "answer.result.filter((one) => one.id === '$worker').map((one) => one.id)"; }
google_has() { grep -qxF "$1.googleapis.com" <<<"$services"; }
database_exists() { gc firestore databases list --format='value(name)' | sed -n 's|.*/databases/(default)$|(default)|p'; }
in_record() { grep -qF "$1" <<<"$record"; }

echo "== Looking at what is there. Nothing is deleted yet"
signed_in
workers_token=$(wrangler auth token --json | lines '[answer.token].filter(Boolean)')
[ -n "$workers_token" ] || stop "Sign in to Cloudflare with: npx wrangler@4.177.0 login"
prepare_terraform
found=$(cloudflare GET "zones?name=$DOMAIN" | lines 'answer.result.map((one) => one.id + " " + one.account.id)')
read -r zone account <<<"$found"
[ -n "$account" ] || stop "The Cloudflare API token cannot see $DOMAIN."

record=$(tf state list)
others=$(tf show -json | lines "(answer.values?.root_module?.resources ?? []).filter(({ mode, type, values }) => mode === 'managed' && (
  (type.startsWith('google_') && (values.project ?? '$PROJECT') !== '$PROJECT') ||
  (type.startsWith('cloudflare_') && (values.account_id ?? '$account') !== '$account') ||
  (type === 'cloudflare_dns_record' && values.name !== '${API_ORIGIN#https://}'))).map((one) => one.address)")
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
trap '[ $? = 0 ] || echo "This did not finish. Run it again, and it goes on with what is left. If it stops at the same place again, delete that part by hand first." >&2' EXIT

if in_record google_compute_instance.seats; then
  echo "== Stopping the machine" # Cloudflare deletes a tunnel only when nothing uses it
  running=$(gc compute instances list --filter="name=$MACHINE" --zones="$ZONE" --format='value(name)')
  [ -z "$running" ] || gc compute instances stop "$MACHINE" --zone="$ZONE"
fi

echo "== Website"
# The Worker goes before its address, because the address is what shows that the Worker is ours.
if [ -n "$worker_there" ]; then workers DELETE "scripts/$worker" >/dev/null; fi
address=$(workers GET domains | lines "answer.result.filter((one) => one.service === '$worker' && one.hostname === '$WEB_HOST').map((one) => one.id)")
[ -z "$address" ] || workers DELETE "domains/$address" >/dev/null

if in_record google_firestore_database.charts; then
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
  tf state rm google_firestore_database.charts google_firestore_field.not_indexed >/dev/null
fi

echo "== Everything else"
tf destroy -input=false -auto-approve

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
  rest=$(set -e; left)
  [ -n "$rest" ] || break
  if [ "$try" = 6 ]; then
    echo "This is still there. It was not in Terraform's record, or is slow to go. If it is this site's, delete it by hand:
$rest" >&2
    exit 1
  fi
  sleep 10
done
cat <<END

Everything is gone. Wait five minutes before you run setup.sh in this project again: Google keeps the database's name that long.
These stay. They cost nothing, and a new setup uses them again:
  - the Google project itself, its billing and budget, and the Google services that were switched on
  - the Google sign-in: the client ID, the branding and the test users
  - in your Google account, the key that gcloud uses to sign in to machines
  - at Cloudflare, the domain with its settings, the API token, and maybe a certificate for $WEB_HOST
END
