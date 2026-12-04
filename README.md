# ClipGo

Gestor de portapapeles nativo para **Linux (Zorin OS / GNOME)** escrito en **Go** con **GTK 4 + Libadwaita**, inspirado en el historial `Win + V` de Windows.

## Características (v0.2 — X11)

- **Interfaz nativa GTK 4 / Libadwaita**: sigue automáticamente el tema claro/oscuro y acento de Zorin OS.
- **Atajo global `Super + V`**: abre la ventana cerca del cursor (dentro de los bordes de pantalla) y la oculta al instante.
- **Texto e imágenes (PNG)**: captura copias en segundo plano (`--daemon`) con deduplicación SHA-256 y límites de tamaño (`512 KB` texto / `10 MB` imagen).
- **Pegado inteligente en terminales**: detecta la ventana activa vía `xprop` y usa `Ctrl+Shift+V` en terminales Linux o `Ctrl+V` en aplicaciones normales.
- **Privacidad**: botón de **Pausa (modo privado)** e ignorado automático de copias marcadas por gestores de contraseñas (`x-kde-passwordManagerHint`, `application/x-password`, `application/x-keepass`).
- **Fijar (Pin)**: conserva elementos importantes arriba del todo incluso al limpiar el historial.
- **Búsqueda instantánea y navegación por teclado**:
  - Escribir para filtrar al instante
  - `↑` / `↓` para moverse por la lista
  - `Enter` o clic para copiar y pegar automáticamente (`xdotool` en X11)
  - `Supr` para eliminar el elemento seleccionado
  - `Esc` o clic fuera para ocultar la ventana

## Requisitos en Zorin OS 18.1 / Ubuntu 24.04

```bash
sudo apt-get update
sudo apt-get install -y pkg-config libgtk-4-dev libadwaita-1-dev libgirepository1.0-dev xdotool x11-utils
```

*(Nota: `x11-utils` provee `xprop`, incluido por defecto en sesiones X11 de Zorin OS).*

Además requiere **Go 1.22+** (probado con **Go 1.27.4**).

## Instalación

```bash
./scripts/install.sh
```

El instalador:
1. Compila el binario en `~/.local/bin/clipgo`.
2. Configura el inicio automático en `~/.config/autostart/clipgo.desktop` (`--daemon`).
3. Libera `<Super>v` de la bandeja de notificaciones de GNOME (manteniendo `<Super>m`) y lo asigna como atajo personalizado para abrir ClipGo.
4. Inicia el servicio en segundo plano.

Para desinstalar y restaurar el atajo original de GNOME:

```bash
./scripts/uninstall.sh
```

## Almacenamiento y privacidad

El historial se guarda localmente en `~/.local/share/clipgo/` (`history.json` e `images/*.png`) con permisos restringidos (`0700` para carpetas y `0600` para archivos). Los elementos **no se cifran** en esta versión; evita copiar contraseñas sensibles si compartes tu sesión de usuario.

## Hoja de ruta

- **Fase 1 (actual)**: Zorin OS / GNOME sobre **X11** (`gtk4` + `libadwaita` + `xdotool`).
- **Fase 2**: Soporte para **Wayland** aislado en `internal/clipboard`.

## Licencia

Distribuido bajo licencia **GPL-3.0**. Consulta el archivo [LICENSE](LICENSE).
