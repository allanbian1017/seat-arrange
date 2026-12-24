#!/usr/bin/env bash
# Makes everything in Google Cloud, then prepares the machine. Running it again is safe: it changes only what
# differs, and brings the settings and the machine's software up to date. Start with docs/google-cloud.md.
#   bash deploy/setup.sh         shows what will change, asks, and does it
#   bash deploy/setup.sh plan    only shows it
. "$(dirname "$0")/common.sh"

echo "Project: $PROJECT. Site: $SITE_ORIGIN. Admin: $ADMIN_EMAIL."
echo "Google charges about 3.65 US dollars a month for the machine's internet address."

echo "== Google Cloud"
# Terraform borrows the sign-in of gcloud for an hour, so there is no key to keep.
GOOGLE_OAUTH_ACCESS_TOKEN=$(gc auth print-access-token)
export GOOGLE_OAUTH_ACCESS_TOKEN
export TF_VAR_project=$PROJECT TF_VAR_region=$REGION TF_VAR_zone=$ZONE TF_VAR_machine=$MACHINE
tf() { terraform -chdir=deploy/terraform "$@"; }
tf init -input=false >/dev/null
case ${1:-} in
  '') tf apply ;; # shows the changes and waits for "yes"
  plan) tf plan; exit ;;
  *) echo "Unknown: $1" >&2; exit 1 ;;
esac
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
SITE_ORIGIN=$SITE_ORIGIN
ADMIN_EMAIL=$ADMIN_EMAIL
GOOGLE_CLIENT_ID=$GOOGLE_CLIENT_ID
WEB_DIR=/opt/seats/current/web
ADDRESS=127.0.0.1:8080
END
# shellcheck disable=SC2016 # for the shell on the machine
COPYFILE_DISABLE=1 tar -C "$new" -cz . | on_machine 'set -e; t=$(mktemp -d); tar -xz -C "$t"; sudo bash "$t/machine.sh"; rm -rf "$t"'

echo "== Cloudflare Tunnel"
echo "Paste the tunnel's token. Nothing appears while you paste. Leave it empty to keep the one on the machine."
read -r -s -p "Token: " token
echo
if [ -n "$token" ]; then
  # Through the connection, so that it is never part of a command or a file on this computer.
  printf '%s' "$token" | on_machine 'sudo sh -c "umask 077; cat > /etc/seats/tunnel.token.new && mv /etc/seats/tunnel.token.new /etc/seats/tunnel.token && systemctl restart cloudflared"'
fi
unset token

echo
echo "Done. Now put the site on the machine with: npm run deploy"
