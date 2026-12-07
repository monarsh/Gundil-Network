#!/bin/sh
# Installs gundild as a systemd service. The AppImage runs this with pkexec.
# Usage: install-service.sh /path/to/gundild
set -eu
SRC="$1"
install -d -m 755 /opt/gundil
install -m 755 "$SRC" /opt/gundil/gundild
cat > /etc/systemd/system/gundild.service <<'UNIT'
[Unit]
Description=Gundil Network peer daemon
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=/opt/gundil/gundild
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
UNIT
systemctl daemon-reload
systemctl enable gundild >/dev/null 2>&1 || true
systemctl restart gundild
