#!/usr/bin/env bash
# Runs on the machine as root, and changes which version of the server is running.
#   release.sh install <version>   installs the files next to this script; goes back if they do not work
#   release.sh online <version> <website> <api>
#                                  notes that its website is online too: its number at Cloudflare, and the address it asks
#   release.sh before              shows the version before the current one, and what was noted about its website
#   release.sh back <version>      goes back to that version, if it still is the one before
#   release.sh list
# Only one of these runs at a time, apart from list. Another one is refused and changes nothing (docs/adr/0047).
# Versions start with their date by this machine's clock, so their names sort by age.
set -euo pipefail
root=${SEATS_ROOT:-/opt/seats}
tries=${SEATS_TRIES:-30}

current() { if [ -L "$root/current" ]; then basename "$(readlink "$root/current")"; fi; }
versions() { for dir in "$root"/versions/*/; do [ ! -d "$dir" ] || basename "$dir"; done; }

# Until this script and what it started have ended, nobody else can change anything. The system holds the lock, not the file,
# so it never stays behind, also after a crash or a restart. A rollback runs the script of the version that is running, so
# every later version has to keep this lock.
lock() {
  exec 9>"$root/lock"
  flock -n 9 || { echo "Someone else is changing the version on this machine right now, so this changed nothing here. Wait a minute, and look at npm run deploy:list before you try again." >&2; exit 1; }
}

# The version before the current one. Its website was online.
before() {
  local now old
  now=$(current)
  old=$(versions | sort | awk -v now="$now" '$0 < now' | tail -n 1)
  [ -n "$old" ] || { echo "There is no version before $now." >&2; return 1; }
  echo "$old"
}

# Starts a version and waits until exactly that version answers.
start() {
  ln -sfn "versions/$1" "$root/current"
  systemctl restart seats || return 1
  for _ in $(seq 1 "$tries"); do
    if curl -fsS -m 2 http://127.0.0.1:8080/healthz 2>/dev/null | grep -qF "\"$1\""; then return 0; fi
    sleep 1
  done
  return 1
}

case ${1:-} in
  install)
    version=${2:?version}
    lock
    old=$(current)
    # An older one would count as the first to remove. It can come late, if someone else deployed while it was built.
    if [ -n "$old" ] && [[ ! "$version" > "$old" ]]; then
      echo "$version is not newer than $old, which is running. So nothing was changed. Run npm run deploy again." >&2
      exit 1
    fi
    here=$(cd "$(dirname "$0")" && pwd)
    mkdir -p "$root/versions/$version"
    cp -R "$here/." "$root/versions/$version/"
    chmod -R u=rwX,go=rX "$root/versions/$version"
    if start "$version"; then
      echo "$version is running."
      # Nobody can go back to a version whose website never came online. A version newer than the one that ran until now
      # was left by going back, so nobody should get it again.
      versions | while read -r name; do
        if [ "$name" != "$version" ] && { [ ! -e "$root/versions/$name/online" ] || { [ -n "$old" ] && [[ "$name" > "$old" ]]; }; }; then
          rm -rf "${root:?}/versions/${name:?}"
        fi
      done
      exit
    fi
    echo "$version did not answer." >&2
    journalctl -u seats -n 20 --no-pager >&2 || true
    if [ -n "$old" ]; then
      if start "$old"; then echo "Went back to $old." >&2; else echo "$old does not answer either." >&2; fi
    else
      systemctl stop seats
      rm -f "$root/current"
    fi
    rm -rf "${root:?}/versions/${version:?}"
    exit 1
    ;;
  online)
    version=${2:?version}
    website=${3:?website}
    api=${4:?api}
    # A version that is being installed must not count as one of the last three: if it fails, a good one would be gone.
    lock
    [ "$version" = "$(current)" ] || { echo "$version is not running." >&2; exit 1; }
    echo "$website $api" > "$root/versions/$version/online"
    # Keep the last three
    versions | sort -r | tail -n +4 | while read -r name; do rm -rf "${root:?}/versions/${name:?}"; done
    ;;
  before)
    lock # deploy.sh asks this before it takes the website back, so it finds out in time
    old=$(before)
    echo "$old $(cat "$root/versions/$old/online")"
    ;;
  back)
    old=${2:?version}
    lock
    now=$(current)
    if [ "$now" = "$old" ]; then echo "$old is running already."; exit; fi
    # Someone else may have changed it meanwhile. The server must not get older than the website.
    [ "$(before)" = "$old" ] || { echo "$old is no longer the version before $now." >&2; exit 1; }
    if start "$old"; then echo "$old is running."; exit; fi
    echo "$old did not answer. Returning to $now." >&2
    start "$now"
    exit 1
    ;;
  list)
    versions | sort -r | while read -r name; do
      if [ "$name" = "$(current)" ]; then echo "$name  (running)"; else echo "$name"; fi
    done
    ;;
  *) echo "Usage: release.sh install <version> | online <version> <website> <api> | before | back <version> | list" >&2; exit 1 ;;
esac
