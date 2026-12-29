#!/usr/bin/env bash
# Prepares the machine itself. setup.sh copies it over and runs it as root. Running it again is safe.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
export DEBIAN_FRONTEND=noninteractive

timedatectl set-timezone Asia/Taipei # for the hour of the restart below; the server itself does not use it

# Cloudflare's own package source, so that its updates install by themselves too
apt-get update -q
apt-get install -yq ca-certificates curl unattended-upgrades
curl -fsSL https://pkg.cloudflare.com/cloudflare-main.gpg -o /usr/share/keyrings/cloudflare-main.gpg
echo 'deb [signed-by=/usr/share/keyrings/cloudflare-main.gpg] https://pkg.cloudflare.com/cloudflared any main' \
  > /etc/apt/sources.list.d/cloudflared.list
apt-get update -q
apt-get install -yq cloudflared

cat > /etc/apt/apt.conf.d/20auto-upgrades <<'END'
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
END
# Added to Debian's own list of security updates. The restart happens only when an update needs one.
cat > /etc/apt/apt.conf.d/52seats <<'END'
Unattended-Upgrade::Origins-Pattern { "origin=cloudflared"; };
Unattended-Upgrade::Automatic-Reboot "true";
Unattended-Upgrade::Automatic-Reboot-WithUsers "true";
Unattended-Upgrade::Automatic-Reboot-Time "04:00";
END
# The package of cloudflared does not restart the tunnel. So after every update: if the program that runs is no longer the
# one on the disk, restart it.
cat > /etc/apt/apt.conf.d/53seats-tunnel <<'END'
DPkg::Post-Invoke { "readlink /proc/$(systemctl show -P MainPID cloudflared)/exe | grep -q deleted && systemctl try-restart cloudflared || true"; };
END

id seats >/dev/null 2>&1 || useradd --system --user-group --home-dir /opt/seats --shell /usr/sbin/nologin seats
install -d -m 755 /opt/seats /opt/seats/versions
install -d -m 700 /etc/seats
install -m 600 "$here/server.env" /etc/seats/server.env
# Signs the teachers' sessions. It is made here and never leaves the machine. Deleting it signs everyone out.
[ -s /etc/seats/jwt.key ] || (umask 077; head -c 32 /dev/urandom > /etc/seats/jwt.key)

install -m 644 "$here"/*.service /etc/systemd/system/
systemctl daemon-reload
systemctl enable -q seats cloudflared
[ ! -e /opt/seats/current ] || systemctl restart seats
[ ! -s /etc/seats/tunnel.token ] || systemctl restart cloudflared
echo "The machine is ready."
