#!/bin/sh
# Builds the headless Linux packages (no GUI, for servers):
#   Gundil-Network-<version>-linux-x86_64-headless.tar.gz
#   Gundil-Network-<version>-headless-amd64.deb  (package name: gundil-headless)
# Usage: build-headless.sh <version> <gundild-binary> <out-dir>
set -eu
VER="$1"; DAEMON="$2"; OUT="$3"
HERE="$(cd "$(dirname "$0")" && pwd)"
mkdir -p "$OUT"
OUT="$(cd "$OUT" && pwd)"

# --- tar.gz ---
TMP="$(mktemp -d)"
DIR="$TMP/gundil-network-$VER"
mkdir -p "$DIR"
install -m 755 "$DAEMON" "$DIR/gundild"
install -m 644 "$HERE/gundild.service" "$DIR/gundild.service"
cat > "$DIR/install.sh" <<'INST'
#!/bin/sh
# Installs or updates gundild as a systemd service. Run as root: sudo ./install.sh
set -eu
HERE="$(cd "$(dirname "$0")" && pwd)"
[ "$(id -u)" = 0 ] || { echo "run as root: sudo $0"; exit 1; }
for t in ip iptables; do command -v $t >/dev/null || echo "warning: '$t' is missing (install iproute2 and iptables)"; done
install -d -m 755 /opt/gundil
install -m 755 "$HERE/gundild" /opt/gundil/gundild
ln -sf /opt/gundil/gundild /usr/local/bin/gundild
install -m 644 "$HERE/gundild.service" /etc/systemd/system/gundild.service
systemctl daemon-reload
systemctl enable gundild >/dev/null 2>&1 || true
systemctl restart gundild
echo "Gundil Network installed. Next: gundild join <network-key> [device-name]"
INST
cat > "$DIR/uninstall.sh" <<'UNINST'
#!/bin/sh
# Removes gundild. The config in /var/lib/gundil stays; delete it by hand if you want.
set -eu
[ "$(id -u)" = 0 ] || { echo "run as root: sudo $0"; exit 1; }
systemctl disable --now gundild >/dev/null 2>&1 || true
rm -f /etc/systemd/system/gundild.service /usr/local/bin/gundild /opt/gundil/gundild
systemctl daemon-reload
echo "Gundil Network removed."
UNINST
chmod 755 "$DIR/install.sh" "$DIR/uninstall.sh"
cat > "$DIR/README.txt" <<READ
Gundil Network $VER - headless Linux x86_64 (no GUI)

Install:   sudo ./install.sh
Join:      gundild join <network-key> [device-name]
Status:    gundild status
Subnets:   gundild set subnets 192.168.1.0/24      (share a LAN; "none" to stop)
Routes:    gundild set accept-routes on            (use subnets of other peers)
Logs:      gundild logs -f
Help:      gundild help
Remove:    sudo ./uninstall.sh

Needs: systemd, iproute2, iptables. The config is /var/lib/gundil/config.json.
READ
tar -C "$TMP" -czf "$OUT/Gundil-Network-${VER}-linux-x86_64-headless.tar.gz" "gundil-network-$VER"
rm -rf "$TMP"

# --- deb ---
ROOT="$(mktemp -d)"
chmod 755 "$ROOT"
mkdir -p "$ROOT/DEBIAN" "$ROOT/opt/gundil" "$ROOT/usr/bin" "$ROOT/lib/systemd/system"
install -m 755 "$DAEMON" "$ROOT/opt/gundil/gundild"
ln -s /opt/gundil/gundild "$ROOT/usr/bin/gundild"
install -m 644 "$HERE/gundild.service" "$ROOT/lib/systemd/system/gundild.service"
cat > "$ROOT/DEBIAN/control" <<CTRL
Package: gundil-headless
Version: $(echo "$VER" | tr - '~')
Section: net
Priority: optional
Architecture: amd64
Depends: iproute2, iptables
Conflicts: gundil
Replaces: gundil
Maintainer: Gundil Network <noreply@gundil.invalid>
Description: Serverless peer-to-peer mesh VPN (headless, no GUI)
 Daemon and command-line tool for servers. Peers find each other on public
 Nostr relays and connect with WebRTC. Linux peers can share local subnets.
CTRL
cat > "$ROOT/DEBIAN/postinst" <<'POST'
#!/bin/sh
set -e
if [ -d /run/systemd/system ]; then
  systemctl daemon-reload
  systemctl enable gundild >/dev/null 2>&1 || true
  systemctl restart gundild || true
fi
echo "Gundil Network: run 'gundild join <network-key> [device-name]' to connect."
POST
cat > "$ROOT/DEBIAN/prerm" <<'PRE'
#!/bin/sh
set -e
if [ -d /run/systemd/system ]; then
  systemctl stop gundild || true
  if [ "$1" = remove ]; then systemctl disable gundild >/dev/null 2>&1 || true; fi
fi
PRE
chmod 755 "$ROOT/DEBIAN/postinst" "$ROOT/DEBIAN/prerm"
dpkg-deb --root-owner-group --build "$ROOT" "$OUT/Gundil-Network-${VER}-headless-amd64.deb"
rm -rf "$ROOT"
