#!/usr/bin/env bash
# Makes everything in Google Cloud and Cloudflare, then prepares the machine. Running it again is safe: it changes only what
# differs, and brings the settings and the machine's software up to date. Start with docs/google-cloud.md.
#   bash deploy/setup.sh         shows what will change, asks, and does it
#   bash deploy/setup.sh plan    only shows it
. "$(dirname "$0")/common.sh"

echo "Project: $PROJECT. Website: $WEB_ORIGIN. Server: $API_ORIGIN. Admin: $ADMIN_EMAIL."
echo "Google charges about 3.65 US dollars a month for the machine's internet address."

if [ -z "${CLOUDFLARE_API_TOKEN:-}" ]; then
  echo "Paste your Cloudflare API token. Nothing appears while you paste, and it is not saved."
  read -r -s -p "Token: " CLOUDFLARE_API_TOKEN
  echo
fi
export CLOUDFLARE_API_TOKEN

echo "== Google Cloud and Cloudflare"
# Terraform borrows the sign-in of gcloud for an hour, so there is no key to keep.
GOOGLE_OAUTH_ACCESS_TOKEN=$(gc auth print-access-token)
export GOOGLE_OAUTH_ACCESS_TOKEN
export TF_VAR_project=$PROJECT TF_VAR_region=$REGION TF_VAR_zone=$ZONE TF_VAR_machine=$MACHINE TF_VAR_domain=$DOMAIN TF_VAR_host=${API_ORIGIN#https://}
TF_VAR_domain_settings=$([ "$DOMAIN_SETTINGS" = yes ] && echo true || echo false)
export TF_VAR_domain_settings
tf() { terraform -chdir=deploy/terraform "$@"; }
tf init -input=false >/dev/null
case ${1:-} in
  '') tf apply ;; # shows the changes and waits for "yes"
  plan) tf plan; exit ;;
  *) echo "Unknown: $1" >&2; exit 1 ;;
esac
tunnel=$(tf output -raw tunnel)
unset GOOGLE_OAUTH_ACCESS_TOKEN

echo "Waiting until the machine answers…"
for try in $(seq 1 20); do
  on_machine true </dev/null >/dev/null 2>&1 && break
  if [ "$try" = 20 ]; then
    on_machine true </dev/null # shows what is wrong
    exit 1
  fi
  sleep 10
done

echo "== Software on the machine"
new=$(mktemp -d)
trap 'rm -rf "$new"' EXIT
cp deploy/machine.sh deploy/seats.service deploy/cloudflared.service "$new/"
cat > "$new/server.env" <<END
GOOGLE_CLOUD_PROJECT=$PROJECT
WEB_ORIGIN=$WEB_ORIGIN
ADMIN_EMAIL=$ADMIN_EMAIL
GOOGLE_CLIENT_ID=$GOOGLE_CLIENT_ID
ADDRESS=127.0.0.1:8080
END
# shellcheck disable=SC2016 # for the shell on the machine
COPYFILE_DISABLE=1 tar -C "$new" -cz . | on_machine 'set -e; t=$(mktemp -d); tar -xz -C "$t"; sudo bash "$t/machine.sh"; rm -rf "$t"'

echo "== Cloudflare Tunnel"
# The token goes from Cloudflare through this script to the machine. It is never in a file here, nor part of a command.
printf 'header = "Authorization: Bearer %s"\n' "$CLOUDFLARE_API_TOKEN" |
  curl -fsS --config - "https://api.cloudflare.com/client/v4/$tunnel/token" |
  node -e 'process.stdout.write(JSON.parse(require("fs").readFileSync(0, "utf8")).result)' |
  on_machine 'sudo sh -c "umask 077; cd /etc/seats && cat > token.new && test -s token.new && if cmp -s token.new tunnel.token; then rm token.new; else mv token.new tunnel.token && systemctl restart cloudflared; fi"'

echo
echo "Done. Now put the server and the website online with: npm run deploy"
