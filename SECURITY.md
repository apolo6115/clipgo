# Security Policy

## Supported Versions

| Version | Supported |
|---|---|
| `0.3.x` | Yes |
| `< 0.3.0` | No |

## Local Storage & Threat Model

- Clipboard history (`history.json` and `images/*.png`) is stored locally under `$XDG_DATA_HOME/clipgo` (default `~/.local/share/clipgo/`) with `0700` directory permissions and `0600` file permissions.
- History files are **not encrypted at rest** in `0.3.x`. Anyone with read access to your local user account can read copied items.
- ClipGo automatically skips entries tagged with password-manager MIME hints (`x-kde-passwordManagerHint`, `application/x-password`, `application/x-keepass`) and provides a **Pause (Private Mode)** toggle in the popup header.
- Entries larger than `512 KB` (text) or `10 MB` (PNG) are ignored to avoid disk and memory abuse.

## Reporting a Vulnerability

Please **do not** open a public issue for security vulnerabilities. Report privately through GitHub Security Advisories:

- https://github.com/apolo6115/clipgo/security/advisories/new

*(En español: por favor reporta cualquier vulnerabilidad de forma privada en Security Advisories antes de abrir un issue público).*
