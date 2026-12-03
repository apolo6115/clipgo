#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN_DIR="$HOME/.local/bin"
BIN_PATH="$BIN_DIR/clipgo"
AUTOSTART_DIR="$HOME/.config/autostart"
DESKTOP_PATH="$AUTOSTART_DIR/clipgo.desktop"
BINDING_PATH="/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/clipgo/"

mkdir -p "$BIN_DIR" "$AUTOSTART_DIR"

echo "Compilando clipgo en $BIN_PATH..."
cd "$ROOT_DIR"
go build -o "$BIN_PATH" ./cmd/clipgo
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
  gsettings set org.gnome.shell.keybindings toggle-message-tray "['<Super>m']"

  current_list="$(gsettings get org.gnome.settings-daemon.plugins.media-keys custom-keybindings)"
  updated_list="$(python3 - "$current_list" "$BINDING_PATH" <<'PY'
import ast, sys

raw, target = sys.argv[1].strip(), sys.argv[2]
if raw.startswith("@as"):
    items = []
else:
    items = list(ast.literal_eval(raw))
if target not in items:
    items.append(target)
print("[" + ", ".join(repr(x) for x in items) + "]")
PY
)"
  gsettings set org.gnome.settings-daemon.plugins.media-keys custom-keybindings "$updated_list"

  schema="org.gnome.settings-daemon.plugins.media-keys.custom-keybinding:$BINDING_PATH"
  gsettings set "$schema" name "ClipGo"
  gsettings set "$schema" command "$BIN_PATH"
  gsettings set "$schema" binding "<Super>v"
fi

if [ -n "${DISPLAY:-}" ]; then
  pkill -x clipgo >/dev/null 2>&1 || true
  setsid -f "$BIN_PATH" --daemon </dev/null >/dev/null 2>&1
  echo "ClipGo iniciado en segundo plano. Pulsa Super + V para abrirlo."
else
  echo "Instalación completada. Inicia sesión gráfica para arrancar ClipGo."
fi
