package clipboard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/apolo6115/clipgo/internal/store"
	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
)

var imageMIMETypes = []string{
	"image/png",
	"image/jpeg",
	"image/bmp",
	"image/tiff",
}

// Manager bridges GdkClipboard (X11) with the local history store and xdotool auto-paste.
type Manager struct {
	clip       *gdk.Clipboard
	store      *store.Store
	onChange   func()
	pasteDelay time.Duration

	mu            sync.Mutex
	suppressHash  string
	suppressUntil time.Time
}

func New(clip *gdk.Clipboard, st *store.Store, onChange func()) *Manager {
	m := &Manager{
		clip:       clip,
		store:      st,
		onChange:   onChange,
		pasteDelay: 80 * time.Millisecond,
	}
	clip.ConnectChanged(m.handleChanged)
	return m
}

func (m *Manager) handleChanged() {
	if hasImageFormat(m.clip.Formats()) {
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

	if autoPaste {
		go func() {
			time.Sleep(m.pasteDelay)
			// shortcut: xdotool sends Ctrl+V on X11, replace with Wayland backend in Phase 2
			if err := exec.Command("xdotool", "key", "--clearmodifiers", "ctrl+v").Run(); err != nil {
				fmt.Fprintf(os.Stderr, "clipgo: auto-paste failed: %v\n", err)
			}
		}()
	}
	return nil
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

func hasImageFormat(formats *gdk.ContentFormats) bool {
	if formats == nil {
		return false
	}
	for _, mime := range imageMIMETypes {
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
