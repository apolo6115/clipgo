# Changelog

All notable changes to **ClipGo** are documented in this file.

## [1.0.1] - 2026-12-26

### Added
- Vector SVG app icon (`assets/icons/dev.clipgo.ClipGo.svg`) and Freedesktop launcher (`dev.clipgo.ClipGo.desktop` with `StartupWMClass=clipgo`), wired into GTK 4 window defaults, local install/uninstall scripts, and `.deb` packaging.
- Automated GPG-signed **APT repository** published to GitHub Pages (`https://apolo6115.github.io/clipgo/`) on every GitHub release via `.github/workflows/publish-apt.yml`.

### Fixed
- Generic gear fallback icon shown for ClipGo in the GNOME / Zorin OS taskbar.

## [1.0.0] - 2026-12-25

### Added
- Customizable GNOME keyboard shortcut selector inside Preferences (`Super + V`, `Ctrl + Alt + V`, `Alt + V`, `Super + Shift + V`), automatically restoring `Super + V` on the GNOME notification tray when another shortcut is chosen.
- Multiline preview indicator (`↵` and line count) in text cards.
- Native Libadwaita Preferences dialog (gear icon in popup header) backed by `~/.config/clipgo/config.json` (`0600`, atomic save via `os.CreateTemp`).
- Customizable history limits: max unpinned items (`10–500`), save images toggle, max text size (`64–2048 KB`), max image size (`1–25 MB`), and auto-expiration (`Never`, `1 day`, `7 days`, `30 days` for unpinned items).
- Behavior & privacy toggles: X11 auto-paste, X11 open near cursor, and password-manager MIME hint filtering.

### Security
- Wayland `wl-paste` reads now enforce a `2s` timeout and `io.LimitReader` bound matching configured limits.
- X11 auto-paste verifies the active `windowID` matches the window focused before opening ClipGo.
- Enforced `0700` on existing store/config directories and `O_EXCL` temp files (`os.CreateTemp`).
- Added `--pid` filter to `xdotool search` and `permissions: contents: read` in GitHub Actions CI.

### Support Status
- **X11**: stable and tested daily on Zorin OS 18.1 (GNOME 46).
- **Wayland (`wl-clipboard`)**: experimental (unit-tested; pending live Wayland session validation).

## [0.3.0] - 2026-12-14

### Added
- Wayland session detection and clipboard backend (`wl-paste --watch` / `wl-copy`) isolated in `internal/clipboard`, with an inline notice when `wl-clipboard` is not installed.
- One-command GNOME `Super + V` shortcut setup and restore (`clipgo --setup-shortcut` and `clipgo --remove-shortcut`).
- CI verification in `.github/workflows/ci.yml` for `.deb` packaging, checksum, and clean installation on `ubuntu-24.04`.
- Open-source documentation: English `README.md`, Spanish `README.es.md`, `SECURITY.md`, `CHANGELOG.md`, and bug report template.

### Changed
- `scripts/install.sh` and `scripts/uninstall.sh` now delegate GNOME keybinding configuration to `clipgo --setup-shortcut` / `--remove-shortcut`.
- `scripts/build-deb.sh` now includes `Recommends: wl-clipboard`.

## [0.2.0] - 2026-12-03

### Added
- Pause toggle (private mode) with visual banner and automatic filtering for password-manager MIME hints (`x-kde-passwordManagerHint`, `application/x-password`, `application/x-keepass`).
- Smart terminal paste on X11 via `xprop` (`Ctrl+Shift+V` for Linux terminals, `Ctrl+V` elsewhere).
- Near-cursor popup positioning on X11 clamped within screen margins.
- Storage size limits (`512 KB` text, `10 MB` PNG).
- `--version` / `-v` flag, `.deb` packaging script (`scripts/build-deb.sh`), `CONTRIBUTING.md`, and GitHub Actions CI.

## [0.1.0] - 2026-12-03

### Added
- Initial native GTK 4 + Libadwaita clipboard manager for Zorin OS 18.1 / GNOME (X11).
- Text & PNG image history with SHA-256 deduplication, pinning, instant search, keyboard navigation, atomic JSON storage (`0700`/`0600`), and `Super + V` integration.
