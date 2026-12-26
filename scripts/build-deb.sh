#!/usr/bin/env bash
set -euo pipefail
umask 022

VERSION="${1:-1.0.1}"
ARCH="amd64"
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="$ROOT_DIR/dist"
PKG_NAME="clipgo_${VERSION}_${ARCH}"
STAGE_DIR="$(mktemp -d)"

cleanup() {
  rm -rf "$STAGE_DIR"
}
trap cleanup EXIT

mkdir -p \
  "$DIST_DIR" \
  "$STAGE_DIR/DEBIAN" \
  "$STAGE_DIR/usr/bin" \
  "$STAGE_DIR/etc/xdg/autostart" \
  "$STAGE_DIR/usr/share/applications" \
  "$STAGE_DIR/usr/share/icons/hicolor/scalable/apps" \
  "$STAGE_DIR/usr/share/doc/clipgo"

cd "$ROOT_DIR"
go build -ldflags="-s -w -X main.version=${VERSION}" -o "$STAGE_DIR/usr/bin/clipgo" ./cmd/clipgo
chmod 0755 "$STAGE_DIR/usr/bin/clipgo"
install -m 0644 "$ROOT_DIR/assets/icons/dev.clipgo.ClipGo.svg" "$STAGE_DIR/usr/share/icons/hicolor/scalable/apps/dev.clipgo.ClipGo.svg"

cat > "$STAGE_DIR/DEBIAN/control" <<EOF
Package: clipgo
Version: ${VERSION}
Section: utils
Priority: optional
Architecture: ${ARCH}
Maintainer: Leonel Bracamonte <73376755+apolo6115@users.noreply.github.com>
Depends: libgtk-4-1 (>= 4.14), libadwaita-1-0 (>= 1.5), xdotool, x11-utils
Recommends: wl-clipboard
Homepage: https://github.com/apolo6115/clipgo
Description: Native GTK 4 / Libadwaita clipboard manager for Linux (X11 & Wayland)
 Clipboard history popup inspired by Windows Win+V, built with Go,
 GTK 4, and Libadwaita for Zorin OS and Ubuntu 24.04+ desktop sessions
 on both X11 and Wayland (via wl-clipboard).
EOF

cat > "$STAGE_DIR/etc/xdg/autostart/clipgo.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=ClipGo
Comment=Historial de portapapeles nativo estilo Win+V
Exec=/usr/bin/clipgo --daemon
Icon=dev.clipgo.ClipGo
Terminal=false
Categories=Utility;
X-GNOME-Autostart-enabled=true
EOF

cat > "$STAGE_DIR/usr/share/applications/dev.clipgo.ClipGo.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=ClipGo
Comment=Historial de portapapeles nativo estilo Win+V
Exec=/usr/bin/clipgo
Icon=dev.clipgo.ClipGo
Terminal=false
Categories=Utility;
StartupWMClass=clipgo
EOF

cat > "$STAGE_DIR/usr/share/doc/clipgo/copyright" <<'EOF'
Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/
Upstream-Name: clipgo
Source: https://github.com/apolo6115/clipgo

Files: *
Copyright: 2026 Leonel Bracamonte
License: GPL-3.0-or-later
 On Debian systems, the complete text of the GNU General Public License
 version 3 can be found in '/usr/share/common-licenses/GPL-3'.
EOF

chmod 0755 "$STAGE_DIR" "$STAGE_DIR/DEBIAN"
dpkg-deb --build --root-owner-group "$STAGE_DIR" "$DIST_DIR/${PKG_NAME}.deb"
(
  cd "$DIST_DIR"
  sha256sum "${PKG_NAME}.deb" > "${PKG_NAME}.deb.sha256"
)

echo "Paquete generado: $DIST_DIR/${PKG_NAME}.deb"
