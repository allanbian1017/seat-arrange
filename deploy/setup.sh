#!/usr/bin/env bash
# Makes everything in Google Cloud, once. Running it again is safe: it keeps what is there, and brings the
# settings and the machine's software up to date. Start with docs/google-cloud.md.
. "$(dirname "$0")/common.sh"

echo "Project: $PROJECT. Site: $SITE_ORIGIN. Admin: $ADMIN_EMAIL."
echo "This makes a database and a machine in $REGION. Google charges about 3.65 US dollars a month for the machine's internet address."
read -r -p "Go on? (yes/no) " answer
[ "$answer" = yes ] || exit 1

echo "== Google services"
gc services enable compute.googleapis.com firestore.googleapis.com iap.googleapis.com oslogin.googleapis.com

echo "== Database"
# No backups and no point-in-time recovery: they would keep deleted student data for longer.
if ! gc firestore databases describe --database='(default)' >/dev/null 2>&1; then
  gc firestore databases create --location="$REGION" --type=firestore-native --delete-protection
fi
# Never searched, so indexing them would only cost money.
for field in charts/students charts/seats charts/locked rounds/students rounds/queue; do
  gc firestore indexes fields update "${field#*/}" --collection-group="${field%/*}" --disable-indexes --async
done

echo "== Account of the server. It may use the database and nothing else"
account="seats-server@$PROJECT.iam.gserviceaccount.com"
if ! gc iam service-accounts describe "$account" >/dev/null 2>&1; then
  gc iam service-accounts create seats-server --display-name="Seating chart server"
fi
for try in 1 2 3 4 5 6; do # a new account takes a moment to be known everywhere
  gc projects add-iam-policy-binding "$PROJECT" --member="serviceAccount:$account" --role=roles/datastore.user --condition=None >/dev/null && break
  [ "$try" -lt 6 ] || exit 1
  sleep 10
done

echo "== Network. Only Google's own sign-in gateway can reach the machine, and only for maintenance"
if ! gc compute networks describe seats >/dev/null 2>&1; then
  gc compute networks create seats --subnet-mode=custom
fi
if ! gc compute networks subnets describe seats --region="$REGION" >/dev/null 2>&1; then
  gc compute networks subnets create seats --network=seats --region="$REGION" --range=10.10.0.0/28
fi
if ! gc compute firewall-rules describe seats-maintenance >/dev/null 2>&1; then
  gc compute firewall-rules create seats-maintenance --network=seats --direction=INGRESS --allow=tcp:22 --source-ranges=35.235.240.0/20
fi

echo "== Machine"
# Free only as an e2-micro with a standard disk of at most 30 GB, in a US region.
if ! gc compute instances describe "$MACHINE" --zone="$ZONE" >/dev/null 2>&1; then
  gc compute instances create "$MACHINE" --zone="$ZONE" --machine-type=e2-micro \
    --image-family=debian-13 --image-project=debian-cloud --boot-disk-type=pd-standard --boot-disk-size=30GB \
    --network=seats --subnet=seats --network-tier=STANDARD \
    --service-account="$account" --scopes=https://www.googleapis.com/auth/datastore \
    --metadata=enable-oslogin=TRUE --shielded-secure-boot --shielded-vtpm --shielded-integrity-monitoring
fi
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
