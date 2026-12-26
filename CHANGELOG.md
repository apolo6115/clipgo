# Changelog

All notable changes to **ClipGo** are documented in this file.

## [0.4.0] - 2026-12-25

### Added
- Native Libadwaita Preferences dialog (gear icon in popup header) backed by `~/.config/clipgo/config.json` (`0600`, atomic save).
- Customizable history limits: max unpinned items (`10–500`), save images toggle, max text size (`64–2048 KB`), max image size (`1–25 MB`), and auto-expiration (`Never`, `1 day`, `7 days`, `30 days` for unpinned items).
- Behavior & privacy toggles: X11 auto-paste, X11 open near cursor, and password-manager MIME hint filtering.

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
