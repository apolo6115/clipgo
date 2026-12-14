#!/usr/bin/env bash
set -euo pipefail

BIN_PATH="$HOME/.local/bin/clipgo"
DESKTOP_PATH="$HOME/.config/autostart/clipgo.desktop"

pkill -x clipgo >/dev/null 2>&1 || true

if [ -x "$BIN_PATH" ] && command -v gsettings >/dev/null 2>&1; then
  "$BIN_PATH" --remove-shortcut || true
fi

rm -f "$BIN_PATH" "$DESKTOP_PATH"

echo "ClipGo desinstalado y atajo Super + V restaurado."
echo "Nota: tu historial local en ~/.local/share/clipgo/ se conservó intacto."
