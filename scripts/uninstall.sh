#!/usr/bin/env bash
set -euo pipefail

APP_ID="dev.clipgo.ClipGo"
BIN_PATH="$HOME/.local/bin/clipgo"
DESKTOP_PATH="$HOME/.config/autostart/clipgo.desktop"
APP_DESKTOP_PATH="$HOME/.local/share/applications/${APP_ID}.desktop"
ICON_PATH="$HOME/.local/share/icons/hicolor/scalable/apps/${APP_ID}.svg"

pkill -x clipgo >/dev/null 2>&1 || true

if [ -x "$BIN_PATH" ] && command -v gsettings >/dev/null 2>&1; then
  "$BIN_PATH" --remove-shortcut || true
fi

rm -f "$BIN_PATH" "$DESKTOP_PATH" "$APP_DESKTOP_PATH" "$ICON_PATH"

if command -v gtk-update-icon-cache >/dev/null 2>&1; then
  gtk-update-icon-cache -q -f -t "$HOME/.local/share/icons/hicolor" 2>/dev/null || true
fi
if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$HOME/.local/share/applications" 2>/dev/null || true
fi

echo "ClipGo desinstalado y atajo Super + V restaurado."
echo "Nota: tu historial local en ~/.local/share/clipgo/ se conservó intacto."
