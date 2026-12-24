#!/usr/bin/env bash
# Puts the site as it is in Git on the machine. If the new version does not answer there, the old one comes back.
#   npm run deploy            builds and installs
#   npm run deploy:back       goes back to the version before the current one
#   npm run deploy:list       shows the versions on the machine
. "$(dirname "$0")/common.sh"

if [ $# -gt 0 ]; then
  case $1 in
    back | list) on_machine "sudo bash /opt/seats/current/release.sh $1" ;;
    *) echo "Unknown: $1" >&2; exit 1 ;;
  esac
  exit
fi

if [ -n "$(git status --porcelain)" ]; then
  echo "There are changes that are not in Git yet. Commit them first, so that it stays clear what is online." >&2
  exit 1
fi
version="$(date -u +%Y%m%d-%H%M%S)-$(git rev-parse --short HEAD)"

echo "== Building $version"
new=$(mktemp -d)
trap 'rm -rf "$new"' EXIT
npm run -s build
cp -R dist "$new/web"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go -C server build -trimpath -ldflags "-s -w -X main.version=$version" -o "$new/seats" .
cp deploy/release.sh "$new/"

echo "== Installing"
COPYFILE_DISABLE=1 tar -C "$new" -cz . | on_machine "set -e; t=\$(mktemp -d); tar -xz -C \"\$t\"; sudo bash \"\$t/release.sh\" install $version || { rm -rf \"\$t\"; exit 1; }; rm -rf \"\$t\""

echo "== Checking $SITE_ORIGIN"
for _ in 1 2 3 4 5 6; do
  if curl -fsS -m 10 "$SITE_ORIGIN/healthz" 2>/dev/null | grep -qF "\"$version\""; then
    echo "$version is online."
    exit
  fi
  sleep 5
done
echo "$version runs on the machine, but $SITE_ORIGIN does not show it. Check the tunnel in Cloudflare." >&2
exit 1
