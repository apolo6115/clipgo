#!/usr/bin/env bash
set -euo pipefail

BIN_PATH="$HOME/.local/bin/clipgo"
DESKTOP_PATH="$HOME/.config/autostart/clipgo.desktop"
BINDING_PATH="/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/clipgo/"

pkill -x clipgo >/dev/null 2>&1 || true
rm -f "$BIN_PATH" "$DESKTOP_PATH"

if command -v gsettings >/dev/null 2>&1; then
  current_list="$(gsettings get org.gnome.settings-daemon.plugins.media-keys custom-keybindings)"
  updated_list="$(python3 - "$current_list" "$BINDING_PATH" <<'PY'
import ast, sys

raw, target = sys.argv[1].strip(), sys.argv[2]
if raw.startswith("@as"):
    items = []
else:
    items = [x for x in ast.literal_eval(raw) if x != target]
print("@as []" if not items else "[" + ", ".join(repr(x) for x in items) + "]")
PY
)"
  gsettings set org.gnome.settings-daemon.plugins.media-keys custom-keybindings "$updated_list"

  schema="org.gnome.settings-daemon.plugins.media-keys.custom-keybinding:$BINDING_PATH"
  gsettings reset "$schema" name || true
  gsettings reset "$schema" command || true
  gsettings reset "$schema" binding || true

  gsettings set org.gnome.shell.keybindings toggle-message-tray "['<Super>v', '<Super>m']"
fi

echo "ClipGo desinstalado y atajo Super + V restaurado."
echo "Nota: tu historial local en ~/.local/share/clipgo/ se conservó intacto."
