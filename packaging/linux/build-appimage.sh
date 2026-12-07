#!/bin/sh
# Builds Gundil-Network-<version>-x86_64.AppImage.
# Usage: build-appimage.sh <version> <flutter-bundle-dir> <gundild-binary> <out-dir>
set -eu
VER="$1"; BUNDLE="$2"; DAEMON="$3"; OUT="$4"
HERE="$(cd "$(dirname "$0")" && pwd)"
APPDIR="$(mktemp -d)/Gundil.AppDir"
mkdir -p "$APPDIR/usr/bin"
cp -r "$BUNDLE"/. "$APPDIR/usr/bin/"
install -m 755 "$DAEMON" "$APPDIR/usr/bin/gundild"
install -m 755 "$HERE/install-service.sh" "$APPDIR/usr/bin/install-service.sh"
install -m 644 "$HERE/gundil.desktop" "$APPDIR/gundil.desktop"
install -m 644 "$HERE/../icons/gundil-256.png" "$APPDIR/gundil.png"
install -m 644 "$HERE/../icons/gundil-256.png" "$APPDIR/.DirIcon"
cat > "$APPDIR/AppRun" <<'RUN'
#!/bin/sh
HERE="$(dirname "$(readlink -f "$0")")"
exec "$HERE/usr/bin/gundil" "$@"
RUN
chmod 755 "$APPDIR/AppRun"
TOOL="${APPIMAGETOOL:-appimagetool}"
mkdir -p "$OUT"
ARCH=x86_64 "$TOOL" --no-appstream "$APPDIR" "$OUT/Gundil-Network-${VER}-x86_64.AppImage"
