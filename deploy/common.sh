# shellcheck shell=bash
# Shared by the scripts here that run on your own computer.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

if [ ! -f deploy/settings ]; then
  echo "Copy deploy/settings.example to deploy/settings and fill it in first. See docs/infra-setup-guide.md." >&2
  exit 1
fi
PROJECT='' DOMAIN='' DOMAIN_SETTINGS='' WEB_ORIGIN='' API_ORIGIN='' ADMIN_EMAIL='' GOOGLE_CLIENT_ID=''
# shellcheck source=deploy/settings.example
. deploy/settings
for name in PROJECT DOMAIN DOMAIN_SETTINGS WEB_ORIGIN API_ORIGIN ADMIN_EMAIL GOOGLE_CLIENT_ID; do
  [ -n "${!name}" ] || { echo "$name is empty in deploy/settings." >&2; exit 1; }
done
for name in WEB_ORIGIN API_ORIGIN; do
  case ${!name} in
    https://*[!a-z0-9.-]*) echo "$name must be only https:// and a name in small letters, without a slash at the end." >&2; exit 1 ;;
    https://*.*."$DOMAIN") echo "$name must be right under $DOMAIN, such as https://seat.$DOMAIN. Cloudflare's free certificate covers no deeper ones." >&2; exit 1 ;;
    https://"$DOMAIN" | https://?*."$DOMAIN") ;;
    *) echo "$name must start with https:// and be on $DOMAIN." >&2; exit 1 ;;
  esac
done
[ "$WEB_ORIGIN" != "$API_ORIGIN" ] || { echo "WEB_ORIGIN and API_ORIGIN must be different." >&2; exit 1; }

case $DOMAIN_SETTINGS in
  yes | no) ;;
  *) echo "DOMAIN_SETTINGS must be yes or no." >&2; exit 1 ;;
esac

# shellcheck disable=SC2034 # used by deploy.sh and remove.sh
WEB_HOST=${WEB_ORIGIN#https://}
REGION=us-west1 # Oregon, in the free tier
ZONE=us-west1-b
MACHINE=seats

gc() { gcloud --project="$PROJECT" --quiet "$@"; }
# Runs a command on the machine. The connection goes through Google's sign-in; no port is open to the internet.
on_machine() { gc compute ssh "$MACHINE" --zone="$ZONE" --tunnel-through-iap --command="$1"; }
# The last line a command there answers with. On a new computer, gcloud first makes a key and says so in lines before it.
answer_of_machine() { on_machine "$1" | tail -n 1; }

WRANGLER=wrangler@4.177.0
# Wrangler answers its own questions with yes if it thinks nobody can. CI=false says that this is no automatic build.
wrangler() { CI=false npx --yes "$WRANGLER" "$@" --config deploy/wrangler.jsonc; }
signed_in() {
  wrangler whoami --json >/dev/null && return
  echo "Sign in to Cloudflare first: npx $WRANGLER login" >&2
  exit 1
}

tf() { terraform -chdir=deploy/terraform "$@"; }
# Gives Terraform the settings and both sign-ins, for setup.sh and remove.sh alike.
prepare_terraform() {
  if [ -z "${CLOUDFLARE_API_TOKEN:-}" ]; then
    echo "Paste your Cloudflare API token. Nothing appears while you paste, and it is not saved."
    read -r -s -p "Token: " CLOUDFLARE_API_TOKEN
    echo
  fi
  [ -n "$CLOUDFLARE_API_TOKEN" ] || { echo "No Cloudflare API token was entered." >&2; exit 1; }
  export CLOUDFLARE_API_TOKEN
  # Terraform borrows the sign-in of gcloud for an hour, so there is no key to keep.
  GOOGLE_OAUTH_ACCESS_TOKEN=$(gc auth print-access-token)
  export GOOGLE_OAUTH_ACCESS_TOKEN
  export TF_VAR_project=$PROJECT TF_VAR_region=$REGION TF_VAR_zone=$ZONE TF_VAR_machine=$MACHINE TF_VAR_domain=$DOMAIN TF_VAR_host=${API_ORIGIN#https://}
  TF_VAR_domain_settings=$([ "$DOMAIN_SETTINGS" = yes ] && echo true || echo false)
  export TF_VAR_domain_settings
  tf init -input=false >/dev/null
}
