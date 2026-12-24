# shellcheck shell=bash
# Shared by the scripts here that run on your own computer.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

if [ ! -f deploy/settings ]; then
  echo "Copy deploy/settings.example to deploy/settings and fill it in first. See docs/google-cloud.md." >&2
  exit 1
fi
PROJECT='' DOMAIN='' DOMAIN_SETTINGS='' SITE_ORIGIN='' ADMIN_EMAIL='' GOOGLE_CLIENT_ID=''
# shellcheck source=deploy/settings.example
. deploy/settings
for name in PROJECT DOMAIN DOMAIN_SETTINGS SITE_ORIGIN ADMIN_EMAIL GOOGLE_CLIENT_ID; do
  [ -n "${!name}" ] || { echo "$name is empty in deploy/settings." >&2; exit 1; }
done
case $SITE_ORIGIN in
  https://*[!a-zA-Z0-9.-]*) echo "SITE_ORIGIN must be only https:// and a name, without a slash at the end." >&2; exit 1 ;;
  https://?*) ;;
  *) echo "SITE_ORIGIN must start with https://." >&2; exit 1 ;;
esac
HOST=${SITE_ORIGIN#https://}
case $HOST in
  *.*."$DOMAIN") echo "Use an address right under $DOMAIN, such as seats.$DOMAIN. Cloudflare's free certificate covers no deeper ones." >&2; exit 1 ;;
  "$DOMAIN" | *."$DOMAIN") ;;
  *) echo "SITE_ORIGIN is not on the domain in DOMAIN." >&2; exit 1 ;;
esac

case $DOMAIN_SETTINGS in
  yes | no) ;;
  *) echo "DOMAIN_SETTINGS must be yes or no." >&2; exit 1 ;;
esac

# shellcheck disable=SC2034 # used by setup.sh
REGION=us-west1 # Oregon, in the free tier
ZONE=us-west1-b
MACHINE=seats

gc() { gcloud --project="$PROJECT" --quiet "$@"; }
# Runs a command on the machine. The connection goes through Google's sign-in; no port is open to the internet.
on_machine() { gc compute ssh "$MACHINE" --zone="$ZONE" --tunnel-through-iap --command="$1"; }
