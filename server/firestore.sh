#!/usr/bin/env bash
# Runs a command with a local test database: Google's own Firestore emulator, which needs Java.
#   ./firestore.sh go test ./...
# The emulator is downloaded once, into the same place the Firebase tools use.
#   ./firestore.sh --file      only downloads it, and prints where it is
set -euo pipefail

name=cloud-firestore-emulator-v1.23.0.jar
sha256=05fc86a1b77fd2c2cb145b54a23755a48fdd990699aff2916b8d560bff55867a
file="$HOME/.cache/firebase/emulators/$name"

fail() { echo "$1" >&2; exit 1; }

if [ ! -f "$file" ]; then
  echo "Downloading $name" >&2
  mkdir -p "${file%/*}"
  curl -fsSL -o "$file.$$" "https://storage.googleapis.com/firebase-preview-drop/emulator/$name"
  mv "$file.$$" "$file"
fi
echo "$sha256  $file" | shasum -a 256 -c - >/dev/null 2>&1 ||
  fail "$file is not the expected emulator. Delete it and try again."

if [ "${1:-}" = --file ]; then echo "$file"; exit; fi
[ $# -gt 0 ] || fail 'Say which command to run with the database'

# A port nothing is using right now: nobody answers there.
port=
for _ in {1..20}; do
  try=$((20000 + RANDOM % 20000))
  if ! (exec 3<>"/dev/tcp/127.0.0.1/$try") 2>/dev/null; then port=$try; break; fi
done
[ -n "$port" ] || fail 'No free port was found'

java -jar "$file" --host=127.0.0.1 --port="$port" >/dev/null 2>&1 &
java=$!
trap 'kill "$java" 2>/dev/null || true' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

for _ in {1..300}; do
  kill -0 "$java" 2>/dev/null ||
    fail 'The local test database did not start. It needs Java 21 or later.'
  if curl -fs -o /dev/null "http://127.0.0.1:$port/"; then
    FIRESTORE_EMULATOR_HOST="127.0.0.1:$port" "$@"
    exit
  fi
  sleep 0.1
done
fail 'The local test database did not answer within 30 seconds'
