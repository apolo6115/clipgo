<p>
  <img src="assets/icons/dev.clipgo.ClipGo.svg" width="64" alt="ClipGo">
</p>

# ClipGo

[![CI](https://github.com/apolo6115/clipgo/actions/workflows/ci.yml/badge.svg)](https://github.com/apolo6115/clipgo/actions/workflows/ci.yml)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)

[Read in English](README.md)

Gestor de portapapeles nativo para Linux escrito en **Go** con **GTK 4 + Libadwaita**, inspirado en `Win + V` de Windows. Probado en **Zorin OS 18.1** y **Ubuntu 24.04** (GNOME 46).

<p>
  <img src="assets/screenshots/popup.png" width="320" alt="Ventana flotante de ClipGo en Zorin OS 18.1">&nbsp;
  <img src="assets/screenshots/preferences.png" width="320" alt="Diálogo de Preferencias de ClipGo">
</p>

## Características

- **Interfaz nativa GTK 4 / Libadwaita**: sigue automáticamente el tema claro/oscuro y acento de tu escritorio.
- **Atajo global `Super + V`**: servicio de instancia única (`--daemon`) que abre y oculta la ventana al instante.
- **Texto e imágenes (PNG)**: captura en segundo plano con deduplicación SHA-256 y límites de tamaño (`512 KB` texto / `10 MB` imagen).
- **Fijar y buscar**: conserva elementos fijados arriba del todo, filtra al escribir, elimina ítems individuales o borra todos los no fijados.
- **Preferencias nativas (`~/.config/clipgo/config.json`)**: botón de engranaje con diálogo Libadwaita para elegir el atajo de teclado en GNOME (`Super + V`, `Ctrl + Alt + V`, `Alt + V`, `Super + Shift + V`), máximo de elementos (`10–500`), límites de texto/imagen, guardar imágenes, auto-expiración (`Nunca` / `1` / `7` / `30` días), pegado automático en X11, apertura cerca del cursor y filtro de gestores de contraseñas.
- **Privacidad**:
  - Botón de **Pausa (modo privado)** en la barra superior.
  - Filtrado automático de copias marcadas por gestores de contraseñas (`x-kde-passwordManagerHint`, `application/x-password`, `application/x-keepass`).
- **Navegación por teclado**:
  - Escribir para filtrar al instante
  - `↑` / `↓` para moverse por la lista
  - `Enter` o clic para seleccionar
  - `Supr` para eliminar el elemento seleccionado
  - `Esc` o clic fuera para ocultar

## Soporte X11 vs Wayland

| Capacidad | X11 (**estable**) | Wayland (**experimental**, `wl-clipboard`) |
|---|---|---|
| Captura en segundo plano (texto y PNG) | Sí (`GdkClipboard`) | Sí (`wl-paste --watch`, timeout 2s + límite) |
| Copiar al portapapeles al elegir | Sí | Sí (`wl-copy`) |
| Pegado automático (`Ctrl+V` / `Ctrl+Shift+V` en terminales) | Sí (`xdotool` + `xprop` + guarda de foco) | Pegado manual (`Ctrl+V`) |
| Abrir cerca del cursor | Sí (`xdotool`) | Posición del compositor |

> **Nota sobre Wayland:** instala `wl-clipboard` (`sudo apt install wl-clipboard`) para la captura en segundo plano. Si falta, ClipGo muestra un aviso dentro de la ventana. El soporte Wayland se considera experimental hasta validarse en sesiones Wayland reales.

## Instalación rápida (Zorin OS / Ubuntu 24.04+)

### Opción A: Repositorio APT (recomendado, actualizaciones automáticas)

```bash
curl -fsSL https://apolo6115.github.io/clipgo/clipgo.gpg | sudo tee /usr/share/keyrings/clipgo-archive-keyring.gpg >/dev/null
echo "deb [arch=amd64 signed-by=/usr/share/keyrings/clipgo-archive-keyring.gpg] https://apolo6115.github.io/clipgo stable main" | sudo tee /etc/apt/sources.list.d/clipgo.list >/dev/null
sudo apt update && sudo apt install clipgo
```

### Opción B: Descarga directa del `.deb`

Descarga `clipgo_1.0.1_amd64.deb` desde [Releases](https://github.com/apolo6115/clipgo/releases) e instálalo con:

```bash
sudo apt install ./clipgo_1.0.1_amd64.deb
```

En sesiones Wayland, asegúrate de tener `wl-clipboard`:

```bash
sudo apt install wl-clipboard
```

Luego configura el atajo **`Super + V`** en GNOME con un solo comando e inicia el servicio:

```bash
clipgo --setup-shortcut
clipgo --daemon &
```

*(Para restaurar el atajo original de GNOME más adelante, ejecuta `clipgo --remove-shortcut`).*

## Compilar e instalar desde el código fuente

Requiere **Go 1.27+** (`go.mod`) y encabezados de desarrollo de GTK 4 / Libadwaita:

```bash
sudo apt-get update
sudo apt-get install -y pkg-config libgtk-4-dev libadwaita-1-dev libgirepository1.0-dev xdotool x11-utils
./scripts/install.sh
```

Para desinstalar la versión compilada y restaurar `Super + V`:

```bash
./scripts/uninstall.sh
```

## Almacenamiento y privacidad

El historial se guarda localmente en `~/.local/share/clipgo/` (`history.json` e `images/*.png`) con permisos `0700` en carpetas y `0600` en archivos. Consulta [SECURITY.md](SECURITY.md) para el modelo de amenazas y el canal de reporte de vulnerabilidades.

## Contribuir y licencia

- Guía de contribución: [CONTRIBUTING.md](CONTRIBUTING.md)
- Historial de cambios: [CHANGELOG.md](CHANGELOG.md)
- Licencia: **GPL-3.0** — consulta [LICENSE](LICENSE).
