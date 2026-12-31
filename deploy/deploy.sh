#!/usr/bin/env bash
# Puts the server and the website as they are in Git online: the server on the machine, the website on Cloudflare.
#   npm run deploy            builds and installs
#   npm run deploy:back       goes back to the version before the current one
#   npm run deploy:list       shows the versions on the machine
# The server goes first, and the website is taken back first. So the server only ever has to work with the website of
# its own version and with the one before it.
. "$(dirname "$0")/common.sh"

# Wrangler answers its own questions with yes if it thinks nobody can. CI=false says that this is no automatic build.
wrangler() { CI=false npx --yes wrangler@4.177.0 "$@" --config deploy/wrangler.jsonc; }
signed_in() {
  wrangler whoami --json >/dev/null && return
  echo "Sign in to Cloudflare first: npx wrangler@4.177.0 login" >&2
  exit 1
}
release() { on_machine "sudo bash /opt/seats/current/release.sh $1"; }

back() {
  signed_in
  local before old website api
  before=$(answer_of_machine "sudo bash /opt/seats/current/release.sh before")
  read -r old website api <<<"$before"
  if [ "$api" != "$API_ORIGIN" ]; then
    echo "The website of $old asks $api, but the server is now at $API_ORIGIN. So nothing was changed. To use that version again, run: git checkout ${old##*-} && npm ci && npm run deploy" >&2
    exit 1
  fi

  echo "== Website"
  # Without input, so that it cannot ask: after a "no" it would end as if it had worked.
  wrangler rollback "$website" --message "Back to $old" </dev/null
  echo "== Server"
  # Someone else may be going back to the same version, or have put a new one online. Going back again would then be wrong.
  release "back $old" || {
    echo "The website was taken back to $old, but the server may not run it. npm run deploy:back always goes back one version from the one that is running. So wait a minute, look at npm run deploy:list, and run it again only if that leads to $old. If someone else is changing the site too, agree with them first." >&2
    exit 1
  }
}

case ${1:-} in
  '') ;;
  back) back; exit ;;
  list) release list; exit ;;
  *) echo "Unknown: $1" >&2; exit 1 ;;
esac

# Wrangler asks before it takes over an address that belongs to another website, but only if it can show the question and
# read the answer.
if { [ ! -t 0 ] || [ ! -t 1 ]; } && [ "${ADDRESS_CHECKED:-}" != yes ]; then
  echo "Run this in a terminal, without |, < or >. If $WEB_ORIGIN surely belongs to no other website, ADDRESS_CHECKED=yes allows it anyway." >&2
  exit 1
fi
if [ -n "$(git status --porcelain)" ]; then
  echo "There are changes that are not in Git yet. Commit them first, so that it stays clear what is online." >&2
  exit 1
fi
signed_in
# By the clock of the machine, whichever computer this is: versions are sorted by their names.
time=$(answer_of_machine "date -u +%Y%m%d-%H%M%S")
[[ $time =~ ^[0-9]{8}-[0-9]{6}$ ]] || { echo "The machine did not say what time it is, but: $time" >&2; exit 1; }
version="$time-$(git rev-parse --short HEAD)"

echo "== Building $version"
new=$(mktemp -d)
trap 'rm -rf "$new"' EXIT
VITE_API_ORIGIN=$API_ORIGIN npm run -s build
# -tags= so that no setting of this computer can add the sign-in for tests (docs/adr/0029).
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go -C server build -tags= -trimpath -ldflags "-s -w -X main.version=$version" -o "$new/seats" .
cp deploy/release.sh "$new/"

echo "== Server"
COPYFILE_DISABLE=1 tar -C "$new" -cz . | on_machine "set -e; t=\$(mktemp -d); tar -xz -C \"\$t\"; sudo bash \"\$t/release.sh\" install $version || { rm -rf \"\$t\"; exit 1; }; rm -rf \"\$t\""

echo "Checking $API_ORIGIN"
for try in 1 2 3 4 5 6; do
  curl -fsS -m 10 "$API_ORIGIN/healthz" 2>/dev/null | grep -qF "\"$version\"" && break
  if [ "$try" = 6 ]; then
    echo "$API_ORIGIN does not show $version. The website was not changed. Look at npm run deploy:list: if $version is running, check the tunnel in Cloudflare. If not, someone else has changed it." >&2
    exit 1
  fi
  sleep 5
done

echo "== Website"
# Wrangler also ends as if it had worked when the answer to one of its questions was no. Only a number for the new website
# shows that it is online. Going back needs that number.
WRANGLER_OUTPUT_FILE_PATH="$new/wrangler" wrangler deploy --domain "$WEB_HOST" --tag "$version" --message "$version" &&
  website=$(node -e '
    const lines = require("fs").readFileSync(process.argv[1], "utf8").trim().split("\n").map((line) => JSON.parse(line));
    const id = lines.find(({ type }) => type === "deploy")?.version_id;
    if (id) console.log(id); else process.exit(1);
  ' "$new/wrangler") || {
  echo "The server is new. Whether the website is too is not certain, but the server works with the new one and the one before. Run npm run deploy again." >&2
  exit 1
}
release "online $version $website $API_ORIGIN" || {
  echo "The website of $version was put online, but the machine did not confirm that it noted this. Without the note, you cannot go back to this version later. Run npm run deploy again, but if someone else is changing the site too, agree with them first." >&2
  exit 1
}
echo "$version is online at $WEB_ORIGIN."
