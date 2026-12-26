#!/usr/bin/env bash
set -euo pipefail

VERSION="${1:-1.0.0}"
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN_DIR="$HOME/.local/bin"
BIN_PATH="$BIN_DIR/clipgo"
AUTOSTART_DIR="$HOME/.config/autostart"
DESKTOP_PATH="$AUTOSTART_DIR/clipgo.desktop"

mkdir -p "$BIN_DIR" "$AUTOSTART_DIR"

echo "Compilando clipgo v${VERSION} en $BIN_PATH..."
cd "$ROOT_DIR"
go build -ldflags="-s -w -X main.version=${VERSION}" -o "$BIN_PATH" ./cmd/clipgo
chmod +x "$BIN_PATH"

cat > "$DESKTOP_PATH" <<EOF
[Desktop Entry]
Type=Application
Name=ClipGo
Comment=Historial de portapapeles nativo estilo Win+V
Exec=$BIN_PATH --daemon
Terminal=false
Categories=Utility;
X-GNOME-Autostart-enabled=true
EOF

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
