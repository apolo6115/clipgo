#!/usr/bin/env bash
set -euo pipefail

VERSION="${1:-1.0.1}"
APP_ID="dev.clipgo.ClipGo"
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN_DIR="$HOME/.local/bin"
BIN_PATH="$BIN_DIR/clipgo"
AUTOSTART_DIR="$HOME/.config/autostart"
DESKTOP_PATH="$AUTOSTART_DIR/clipgo.desktop"
APPS_DIR="$HOME/.local/share/applications"
APP_DESKTOP_PATH="$APPS_DIR/${APP_ID}.desktop"
ICON_DIR="$HOME/.local/share/icons/hicolor/scalable/apps"
ICON_PATH="$ICON_DIR/${APP_ID}.svg"

mkdir -p "$BIN_DIR" "$AUTOSTART_DIR" "$APPS_DIR" "$ICON_DIR"

echo "Compilando clipgo v${VERSION} en $BIN_PATH..."
cd "$ROOT_DIR"
go build -ldflags="-s -w -X main.version=${VERSION}" -o "$BIN_PATH" ./cmd/clipgo
chmod +x "$BIN_PATH"

install -m 0644 "$ROOT_DIR/assets/icons/${APP_ID}.svg" "$ICON_PATH"

cat > "$DESKTOP_PATH" <<EOF
[Desktop Entry]
Type=Application
Name=ClipGo
Comment=Historial de portapapeles nativo estilo Win+V
Exec=$BIN_PATH --daemon
Icon=$APP_ID
Terminal=false
Categories=Utility;
X-GNOME-Autostart-enabled=true
EOF

cat > "$APP_DESKTOP_PATH" <<EOF
[Desktop Entry]
Type=Application
Name=ClipGo
Comment=Historial de portapapeles nativo estilo Win+V
Exec=$BIN_PATH
Icon=$APP_ID
Terminal=false
Categories=Utility;
StartupWMClass=clipgo
EOF

if command -v gtk-update-icon-cache >/dev/null 2>&1; then
  gtk-update-icon-cache -q -f -t "$HOME/.local/share/icons/hicolor" 2>/dev/null || true
fi
if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$APPS_DIR" 2>/dev/null || true
fi

if command -v gsettings >/dev/null 2>&1; then
  echo "Configurando atajo Super + V en GNOME..."
  "$BIN_PATH" --setup-shortcut
fi

if [ -n "${DISPLAY:-}${WAYLAND_DISPLAY:-}" ]; then
  pkill -x clipgo >/dev/null 2>&1 || true
  setsid -f "$BIN_PATH" --daemon </dev/null >/dev/null 2>&1
  echo "ClipGo iniciado en segundo plano. Pulsa Super + V para abrirlo."
else
  echo "Instalación completada. Inicia sesión gráfica para arrancar ClipGo."
fi
