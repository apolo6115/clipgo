# Contribuir a ClipGo

¡Gracias por tu interés en mejorar **ClipGo**!

## Entorno de desarrollo (Zorin OS 18.1 / Ubuntu 24.04)

Instala las dependencias de desarrollo necesarias para `gotk4` y `gotk4-adwaita`:

```bash
sudo apt-get update
sudo apt-get install -y pkg-config libgtk-4-dev libadwaita-1-dev libgirepository1.0-dev xdotool x11-utils
```

Requiere **Go 1.27+** (según `go.mod`).

## Verificación antes de abrir un Pull Request

```bash
go vet ./...
go test -v -race ./...
go build -o ./bin/clipgo ./cmd/clipgo
```

## Convenciones del proyecto

- Mantén toda la interacción específica de escritorio (X11 / futuro Wayland) aislada dentro de `internal/clipboard` para no acoplar la interfaz (`internal/ui`) ni el almacenamiento (`internal/store`).
- Evita dependencias nuevas innecesarias: usa primero la librería estándar de Go y GTK 4 / Libadwaita.
- Cualquier nueva lógica no trivial debe incluir pruebas unitarias (idealmente ejecutables sin servidor X11 para que corran en CI).

## Licencia

Al contribuir aceptas que tus aportes se publiquen bajo la licencia **GPL-3.0** descrita en [LICENSE](LICENSE).
