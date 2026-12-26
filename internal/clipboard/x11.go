package clipboard

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/apolo6115/clipgo/internal/config"
	"github.com/apolo6115/clipgo/internal/store"
	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
)

type Session string

const (
	SessionX11     Session = "x11"
	SessionWayland Session = "wayland"
)

var imageMIMETypes = []string{
	"image/png",
	"image/jpeg",
	"image/bmp",
	"image/tiff",
}

var sensitiveMIMETypes = []string{
	"x-kde-passwordManagerHint",
	"application/x-password",
	"application/x-keepass",
}

var terminalClasses = map[string]bool{
	"gnome-terminal":        true,
	"gnome-terminal-server": true,
	"kgx":                   true,
	"tilix":                 true,
	"kitty":                 true,
	"alacritty":             true,
	"wezterm":               true,
	"konsole":               true,
	"xfce4-terminal":        true,
	"terminator":            true,
	"xterm":                 true,
	"urxvt":                 true,
	"rxvt":                  true,
	"st":                    true,
	"ghostty":               true,
	"guake":                 true,
	"tilda":                 true,
	"ptyxis":                true,
	"blackbox":              true,
	"qterminal":             true,
	"lxterminal":            true,
	"mate-terminal":         true,
}

// Manager bridges GdkClipboard / Wayland wl-clipboard with the local history store.
type Manager struct {
	clip          *gdk.Clipboard
	store         *store.Store
	onChange      func()
	pasteDelay    time.Duration
	session       Session
	waylandReady  bool
	sessionNotice string
	cancel        context.CancelFunc

	mu                     sync.Mutex
	paused                 bool
	saveImages             bool
	autoPaste              bool
	openNearCursor         bool
	ignorePasswordManagers bool
	maxTextBytes           int
	maxImageBytes          int
	prevWinID              string
	suppressHash           string
	suppressUntil          time.Time
}

func New(clip *gdk.Clipboard, st *store.Store, onChange func()) *Manager {
	session := detectSession(os.Getenv("XDG_SESSION_TYPE"), os.Getenv("WAYLAND_DISPLAY"))
	m := &Manager{
		clip:                   clip,
		store:                  st,
		onChange:               onChange,
		pasteDelay:             80 * time.Millisecond,
		session:                session,
		saveImages:             true,
		autoPaste:              true,
		openNearCursor:         true,
		ignorePasswordManagers: true,
		maxTextBytes:           store.MaxTextBytes,
		maxImageBytes:          store.MaxImageBytes,
	}

	if session == SessionWayland {
		if waylandToolsAvailable() {
			m.waylandReady = true
			ctx, cancel := context.WithCancel(context.Background())
			m.cancel = cancel
			go m.startWaylandWatcher(ctx)
			return m
		}
		m.sessionNotice = "Sesión Wayland: instala wl-clipboard para captura en segundo plano"
	}

	clip.ConnectChanged(m.handleChanged)
	return m
}

func (m *Manager) SessionNotice() string {
	return m.sessionNotice
}

func (m *Manager) Close() {
	if m.cancel != nil {
		m.cancel()
	}
}

func (m *Manager) SetPaused(paused bool) {
	m.mu.Lock()
	m.paused = paused
	m.mu.Unlock()
}

func (m *Manager) IsPaused() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.paused
}

func (m *Manager) ApplyConfig(cfg config.Config) {
	m.mu.Lock()
	m.saveImages = cfg.SaveImages
	m.autoPaste = cfg.AutoPaste
	m.openNearCursor = cfg.OpenNearCursor
	m.ignorePasswordManagers = cfg.IgnorePasswordManagers
	m.maxTextBytes = cfg.MaxTextKB * 1024
	m.maxImageBytes = cfg.MaxImageMB * 1024 * 1024
	m.mu.Unlock()
}

func (m *Manager) snapshotLimits() (maxTextBytes, maxImageBytes int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.maxTextBytes, m.maxImageBytes
}

// CaptureActiveWindow records the currently focused X11 window before showing the popup.
func (m *Manager) CaptureActiveWindow() {
	if m.session != SessionX11 {
		return
	}
	wid := activeWindowID()
	m.mu.Lock()
	m.prevWinID = wid
	m.mu.Unlock()
}

func (m *Manager) takePrevWindowID() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	wid := m.prevWinID
	m.prevWinID = ""
	return wid
}

func (m *Manager) snapshotSettings() (saveImages, autoPaste, openNearCursor, ignorePasswordManagers bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.saveImages, m.autoPaste, m.openNearCursor, m.ignorePasswordManagers
}

func (m *Manager) handleChanged() {
	if m.IsPaused() {
		return
	}
	saveImages, _, _, ignorePW := m.snapshotSettings()

	formats := m.clip.Formats()
	if ignorePW && hasAnyMIMEType(formats, sensitiveMIMETypes) {
		return
	}

	if hasAnyMIMEType(formats, imageMIMETypes) {
		if !saveImages {
			return
		}
		m.clip.ReadTextureAsync(context.Background(), func(res gio.AsyncResulter) {
			texer, err := m.clip.ReadTextureFinish(res)
			if err != nil || texer == nil {
				return
			}
			tex := gdk.BaseTexture(texer)
			pngBytes := tex.SaveToPNGBytes()
			if pngBytes == nil {
				return
			}
			data := append([]byte(nil), pngBytes.Data()...)
			if len(data) == 0 || m.isSuppressed(sha256Hex(data)) {
				return
			}
			if _, changed, err := m.store.AddImage(data, tex.Width(), tex.Height()); err == nil && changed && m.onChange != nil {
				m.onChange()
			}
		})
		return
	}

	m.clip.ReadTextAsync(context.Background(), func(res gio.AsyncResulter) {
		text, err := m.clip.ReadTextFinish(res)
		if err != nil || text == "" {
			return
		}
		if m.isSuppressed(sha256Hex([]byte(text))) {
			return
		}
		if _, changed, err := m.store.AddText(text); err == nil && changed && m.onChange != nil {
			m.onChange()
		}
	})
}

func (m *Manager) CopyAndPaste(item store.Item, autoPaste bool) error {
	m.suppress(item.Hash, 700*time.Millisecond)

	if m.session == SessionWayland && m.waylandReady {
		// shortcut: Wayland copies to clipboard without synthetic Ctrl+V
		return m.copyWayland(item)
	}

	switch item.Kind {
	case store.KindText:
		m.clip.SetText(item.Text)
	case store.KindImage:
		data, err := m.store.ImageBytes(item)
		if err != nil {
			return err
		}
		provider := gdk.NewContentProviderForBytes("image/png", glib.NewBytesWithGo(data))
		if !m.clip.SetContent(provider) {
			return fmt.Errorf("failed to set clipboard image content")
		}
	default:
		return fmt.Errorf("unsupported item kind %q", item.Kind)
	}

	expectedWID := m.takePrevWindowID()
	_, cfgAutoPaste, _, _ := m.snapshotSettings()
	if autoPaste && cfgAutoPaste && m.session == SessionX11 {
		go func() {
			time.Sleep(m.pasteDelay)
			activeWID := activeWindowID()
			if !shouldAutoPasteTarget(expectedWID, activeWID) {
				fmt.Fprintln(os.Stderr, "clipgo: active window changed, skipping auto-paste")
				return
			}
			shortcut := pasteShortcutForWindowID(activeWID)
			// shortcut: xdotool sends paste shortcut on X11, replace with Wayland backend in Phase 2
			if err := exec.Command("xdotool", "key", "--clearmodifiers", shortcut).Run(); err != nil {
				fmt.Fprintf(os.Stderr, "clipgo: auto-paste failed: %v\n", err)
			}
		}()
	}
	return nil
}

func (m *Manager) copyWayland(item store.Item) error {
	switch item.Kind {
	case store.KindText:
		cmd := exec.Command("wl-copy")
		cmd.Stdin = strings.NewReader(item.Text)
		return cmd.Run()
	case store.KindImage:
		data, err := m.store.ImageBytes(item)
		if err != nil {
			return err
		}
		cmd := exec.Command("wl-copy", "--type", "image/png")
		cmd.Stdin = bytes.NewReader(data)
		return cmd.Run()
	default:
		return fmt.Errorf("unsupported item kind %q", item.Kind)
	}
}

// MoveWindowNearCursor positions a visible window near the X11 pointer within screen bounds.
func (m *Manager) MoveWindowNearCursor(title string, winW, winH int) {
	_, _, nearCursor, _ := m.snapshotSettings()
	if m.session != SessionX11 || !nearCursor {
		return
	}
	mouseOut, err := exec.Command("xdotool", "getmouselocation", "--shell").Output()
	if err != nil {
		return
	}
	cx, cy, ok := parseMouseLocation(string(mouseOut))
	if !ok {
		return
	}
	geomOut, err := exec.Command("xdotool", "getdisplaygeometry").Output()
	if err != nil {
		return
	}
	sw, sh, ok := parseDisplayGeometry(string(geomOut))
	if !ok {
		return
	}

	x, y := clampWindowPos(cx, cy, winW, winH, sw, sh)
	pattern := "^" + title + "$"
	// shortcut: xdotool windowmove on X11, replace with Wayland layer-shell/compositor in Phase 2
	_ = exec.Command("xdotool", "search", "--onlyvisible", "--pid", strconv.Itoa(os.Getpid()), "--name", pattern, "windowmove", strconv.Itoa(x), strconv.Itoa(y)).Run()
}

func activeWindowID() string {
	widOut, err := exec.Command("xdotool", "getactivewindow").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(widOut))
}

func shouldAutoPasteTarget(expectedWID, activeWID string) bool {
	if expectedWID == "" || activeWID == "" {
		return true
	}
	return activeWID == expectedWID
}

func pasteShortcutForWindowID(wid string) string {
	if wid == "" {
		return "ctrl+v"
	}
	classOut, err := exec.Command("xprop", "-id", wid, "WM_CLASS").Output()
	if err != nil {
		return "ctrl+v"
	}
	return pasteShortcutForWMClass(string(classOut))
}

func pasteShortcutForWMClass(wmClassOutput string) string {
	_, rhs, ok := strings.Cut(wmClassOutput, "=")
	if !ok {
		rhs = wmClassOutput
	}
	for _, tok := range strings.Split(rhs, ",") {
		name := strings.ToLower(strings.Trim(strings.TrimSpace(tok), `"`))
		if terminalClasses[name] {
			return "ctrl+shift+v"
		}
	}
	return "ctrl+v"
}

func parseMouseLocation(out string) (x, y int, ok bool) {
	var gotX, gotY bool
	for _, line := range strings.Split(out, "\n") {
		k, v, found := strings.Cut(strings.TrimSpace(line), "=")
		if !found {
			continue
		}
		switch k {
		case "X":
			if n, err := strconv.Atoi(v); err == nil {
				x = n
				gotX = true
			}
		case "Y":
			if n, err := strconv.Atoi(v); err == nil {
				y = n
				gotY = true
			}
		}
	}
	return x, y, gotX && gotY
}

func parseDisplayGeometry(out string) (w, h int, ok bool) {
	fields := strings.Fields(out)
	if len(fields) < 2 {
		return 0, 0, false
	}
	w, err1 := strconv.Atoi(fields[0])
	h, err2 := strconv.Atoi(fields[1])
	if err1 != nil || err2 != nil || w <= 0 || h <= 0 {
		return 0, 0, false
	}
	return w, h, true
}

func clampWindowPos(cursorX, cursorY, winW, winH, screenW, screenH int) (int, int) {
	const margin = 16
	const offset = 12

	x := clampAxis(cursorX+offset, winW, screenW, margin)
	y := clampAxis(cursorY+offset, winH, screenH, margin)
	return x, y
}

func clampAxis(pos, winSize, screenSize, margin int) int {
	maxPos := screenSize - winSize - margin
	if maxPos < margin {
		return 0
	}
	if pos < margin {
		return margin
	}
	if pos > maxPos {
		return maxPos
	}
	return pos
}

func (m *Manager) suppress(hash string, d time.Duration) {
	m.mu.Lock()
	m.suppressHash = hash
	m.suppressUntil = time.Now().Add(d)
	m.mu.Unlock()
}

func (m *Manager) isSuppressed(hash string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.suppressHash == "" || time.Now().After(m.suppressUntil) {
		m.suppressHash = ""
		return false
	}
	return m.suppressHash == hash
}

func hasAnyMIMEType(formats *gdk.ContentFormats, mimes []string) bool {
	if formats == nil {
		return false
	}
	for _, mime := range mimes {
		if formats.ContainMIMEType(mime) {
			return true
		}
	}
	return false
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
