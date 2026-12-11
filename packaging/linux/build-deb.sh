#!/bin/sh
# Builds Gundil-Network-<version>-amd64.deb for Debian, Ubuntu and Linux Mint.
# Usage: build-deb.sh <version> <flutter-bundle-dir> <gundild-binary> <out-dir>
set -eu
VER="$1"; BUNDLE="$2"; DAEMON="$3"; OUT="$4"
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(mktemp -d)"
chmod 755 "$ROOT"
mkdir -p "$ROOT/DEBIAN" "$ROOT/opt/gundil" "$ROOT/usr/bin" "$ROOT/lib/systemd/system" \
  "$ROOT/usr/share/applications" "$ROOT/usr/share/icons/hicolor/scalable/apps"
cp -r "$BUNDLE"/. "$ROOT/opt/gundil/"
install -m 755 "$DAEMON" "$ROOT/opt/gundil/gundild"
install -m 755 "$HERE/install-service.sh" "$ROOT/opt/gundil/install-service.sh"
ln -s /opt/gundil/gundil "$ROOT/usr/bin/gundil"
ln -s /opt/gundil/gundild "$ROOT/usr/bin/gundild"
install -m 644 "$HERE/gundild.service" "$ROOT/lib/systemd/system/gundild.service"
install -m 644 "$HERE/gundil.desktop" "$ROOT/usr/share/applications/gundil.desktop"
for s in 16 32 48 64 128 256; do
  install -D -m 644 "$HERE/../icons/gundil-$s.png" "$ROOT/usr/share/icons/hicolor/${s}x${s}/apps/gundil.png"
done
install -D -m 644 "$HERE/../icons/gundil.png" "$ROOT/usr/share/icons/hicolor/512x512/apps/gundil.png"
install -m 644 "$HERE/../icons/gundil.svg" "$ROOT/usr/share/icons/hicolor/scalable/apps/gundil.svg"
cat > "$ROOT/DEBIAN/control" <<CTRL
Package: gundil
Version: $(echo "$VER" | tr - '~')
Section: net
Priority: optional
Architecture: amd64
Depends: libgtk-3-0, iproute2, iptables
Conflicts: gundil-headless
Replaces: gundil-headless
Maintainer: Gundil Network <noreply@gundil.invalid>
Description: Serverless peer-to-peer mesh VPN
 Peers find each other on public Nostr relays and connect with WebRTC
 (STUN and TURN). Linux peers can share local subnets.
CTRL
cat > "$ROOT/DEBIAN/postinst" <<'POST'
#!/bin/sh
set -e
if [ -d /run/systemd/system ]; then
  systemctl daemon-reload
  systemctl enable gundild >/dev/null 2>&1 || true
  systemctl restart gundild || true
fi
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
mkdir -p "$OUT"
dpkg-deb --root-owner-group --build "$ROOT" "$OUT/Gundil-Network-${VER}-amd64.deb"
rm -rf "$ROOT"
