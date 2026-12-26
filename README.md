<p>
  <img src="assets/icons/dev.clipgo.ClipGo.svg" width="64" alt="ClipGo">
</p>

# ClipGo

[![CI](https://github.com/apolo6115/clipgo/actions/workflows/ci.yml/badge.svg)](https://github.com/apolo6115/clipgo/actions/workflows/ci.yml)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)

[Leer en español](README.es.md)

A native **GTK 4 + Libadwaita** clipboard manager for Linux written in **Go**, inspired by Windows `Win + V`. Tested on **Zorin OS 18.1** and **Ubuntu 24.04** (GNOME 46).

<p>
  <img src="assets/screenshots/popup.png" width="320" alt="ClipGo popup window on Zorin OS 18.1">&nbsp;
  <img src="assets/screenshots/preferences.png" width="320" alt="ClipGo Preferences dialog">
</p>

## Features

- **Native GNOME look & feel**: Built with GTK 4 and Libadwaita, automatically following your system light/dark theme and accent color.
- **Global `Super + V` shortcut**: Single-instance background daemon (`--daemon`) opens and toggles the popup window instantly.
- **Text & PNG images**: Captures text and images with SHA-256 deduplication and size limits (`512 KB` text / `10 MB` PNG).
- **Pin & Search**: Keep important clips pinned at the top, search as you type, delete individual items, or clear all unpinned entries.
- **Native Preferences (`~/.config/clipgo/config.json`)**: Gear icon opens a Libadwaita dialog to customize the GNOME shortcut (`Super + V`, `Ctrl + Alt + V`, `Alt + V`, `Super + Shift + V`), max unpinned items (`10–500`), text/image size limits, toggle image capture, auto-expiration (`Never` / `1` / `7` / `30` days), X11 auto-paste, near-cursor placement, and password-manager filtering.
- **Privacy controls**:
  - **Pause (Private Mode)** toggle in the popup header.
  - Automatic filtering for password-manager MIME hints (`x-kde-passwordManagerHint`, `application/x-password`, `application/x-keepass`).
- **Keyboard navigation**:
  - Type to filter immediately
  - `↑` / `↓` to navigate rows
  - `Enter` or click to select
  - `Delete` to remove the selected item
  - `Esc` or focus loss to hide

## X11 vs Wayland Support

| Capability | X11 (**stable**) | Wayland (**experimental**, `wl-clipboard`) |
|---|---|---|
| Background capture (text & PNG) | Yes (`GdkClipboard`) | Yes (`wl-paste --watch`, 2s timeout + size cap) |
| Copy back to clipboard on select | Yes | Yes (`wl-copy`) |
| Auto-paste (`Ctrl+V` / `Ctrl+Shift+V` in terminals) | Yes (`xdotool` + `xprop` + focus guard) | Manual `Ctrl+V` (no synthetic input) |
| Open near pointer | Yes (`xdotool`) | Compositor placement |

> **Wayland note:** Install `wl-clipboard` (`sudo apt install wl-clipboard`) for background capture on Wayland. If missing, ClipGo displays an in-app notice. Wayland support is currently marked experimental until validated across live Wayland desktop sessions.

## Quick Install (Zorin OS / Ubuntu 24.04+)

### Option A: APT Repository (recommended, automatic updates)

```bash
curl -fsSL https://apolo6115.github.io/clipgo/clipgo.gpg | sudo tee /usr/share/keyrings/clipgo-archive-keyring.gpg >/dev/null
echo "deb [arch=amd64 signed-by=/usr/share/keyrings/clipgo-archive-keyring.gpg] https://apolo6115.github.io/clipgo stable main" | sudo tee /etc/apt/sources.list.d/clipgo.list >/dev/null
sudo apt update && sudo apt install clipgo
```

### Option B: Direct `.deb` download

Download `clipgo_1.0.1_amd64.deb` from [Releases](https://github.com/apolo6115/clipgo/releases) and run:

```bash
sudo apt install ./clipgo_1.0.1_amd64.deb
```

For Wayland sessions, also ensure `wl-clipboard` is installed:

```bash
sudo apt install wl-clipboard
```

Then configure **`Super + V`** in GNOME in one command and start the daemon:

```bash
clipgo --setup-shortcut
clipgo --daemon &
```

*(To restore GNOME's default `Super + V` notification shortcut later, run `clipgo --remove-shortcut`).*

## Build & Install from Source

Requires **Go 1.27+** (`go.mod`) and GTK 4 / Libadwaita development headers:

```bash
sudo apt-get update
sudo apt-get install -y pkg-config libgtk-4-dev libadwaita-1-dev libgirepository1.0-dev xdotool x11-utils
./scripts/install.sh
```

To uninstall a source build and restore GNOME's `Super + V`:

```bash
./scripts/uninstall.sh
```

## Storage & Privacy

Clipboard history is saved locally under `~/.local/share/clipgo/` (`history.json` and `images/*.png`) with `0700` directory permissions and `0600` file permissions. See [SECURITY.md](SECURITY.md) for the full threat model and vulnerability reporting.

## Contributing & License

- Contributions: [CONTRIBUTING.md](CONTRIBUTING.md)
- Changelog: [CHANGELOG.md](CHANGELOG.md)
- License: **GPL-3.0** — see [LICENSE](LICENSE).
