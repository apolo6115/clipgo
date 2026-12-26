package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/apolo6115/clipgo/internal/clipboard"
	"github.com/apolo6115/clipgo/internal/config"
	"github.com/apolo6115/clipgo/internal/store"
	"github.com/diamondburned/gotk4-adwaita/pkg/adw"
	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/diamondburned/gotk4/pkg/pango"
)

const appCSS = `
.clipgo-root {
	padding: 10px;
}
.clipgo-list {
	background: transparent;
}
.clipgo-list > row {
	background-color: @card_bg_color;
	border-radius: 10px;
	margin-bottom: 6px;
	padding: 8px 10px;
	border: 1px solid alpha(@borders, 0.45);
}
.clipgo-list > row:selected {
	border-color: @accent_bg_color;
}
.clipgo-meta {
	font-size: 11px;
}
.clipgo-pin-active {
	color: @accent_color;
}
.clipgo-pause-active {
	color: @warning_color;
}
.clipgo-paused-banner {
	background-color: alpha(@warning_bg_color, 0.22);
	color: @warning_color;
	border-radius: 8px;
	padding: 6px 10px;
	font-size: 12px;
}
`

// Window is the floating Win+V-style clipboard popup built with GTK 4 and Libadwaita.
type Window struct {
	win          *adw.ApplicationWindow
	store        *store.Store
	clip         *clipboard.Manager
	cfg          config.Config
	cfgPath      string
	prefsOpen    bool
	search       *gtk.SearchEntry
	pauseBtn     *gtk.ToggleButton
	pausedBanner *gtk.Label
	listBox      *gtk.ListBox
	stack        *gtk.Stack
	items        []store.Item
	lastShown    time.Time
}

func NewWindow(app *gtk.Application, st *store.Store, clip *clipboard.Manager, cfg config.Config, cfgPath string) *Window {
	installCSS()

	win := adw.NewApplicationWindow(app)
	if appID := app.ApplicationID(); appID != "" {
		gtk.WindowSetDefaultIconName(appID)
		win.SetIconName(appID)
	}
	win.SetTitle("ClipGo")
	win.SetDefaultSize(380, 500)
	win.SetHideOnClose(true)
	win.SetResizable(true)

	search := gtk.NewSearchEntry()
	search.SetHExpand(true)
	search.SetPlaceholderText("Buscar en el portapapeles...")

	pauseBtn := gtk.NewToggleButton()
	pauseBtn.SetIconName("media-playback-pause-symbolic")
	pauseBtn.AddCSSClass("flat")
	pauseBtn.SetTooltipText("Pausar captura (modo privado)")

	clearBtn := gtk.NewButtonFromIconName("user-trash-symbolic")
	clearBtn.AddCSSClass("flat")
	clearBtn.SetTooltipText("Borrar todo (conserva fijados)")

	prefsBtn := gtk.NewButtonFromIconName("emblem-system-symbolic")
	prefsBtn.AddCSSClass("flat")
	prefsBtn.SetTooltipText("Preferencias")

	headerBox := gtk.NewBox(gtk.OrientationHorizontal, 6)
	headerBox.Append(search)
	headerBox.Append(pauseBtn)
	headerBox.Append(clearBtn)
	headerBox.Append(prefsBtn)

	pausedBanner := gtk.NewLabel("Captura en pausa — no se guardarán nuevas copias")
	pausedBanner.AddCSSClass("clipgo-paused-banner")
	pausedBanner.SetXAlign(0)
	pausedBanner.SetVisible(false)

	listBox := gtk.NewListBox()
	listBox.AddCSSClass("clipgo-list")
	listBox.SetSelectionMode(gtk.SelectionSingle)
	listBox.SetActivateOnSingleClick(true)

	scrolled := gtk.NewScrolledWindow()
	scrolled.SetVExpand(true)
	scrolled.SetHExpand(true)
	scrolled.SetChild(listBox)

	emptyLabel := gtk.NewLabel("Historial vacío.\nCopia texto o imágenes para verlos aquí.")
	emptyLabel.AddCSSClass("dim-label")
	emptyLabel.SetJustify(gtk.JustifyCenter)
	emptyLabel.SetVAlign(gtk.AlignCenter)
	emptyLabel.SetHAlign(gtk.AlignCenter)

	stack := gtk.NewStack()
	stack.SetVExpand(true)
	stack.AddNamed(scrolled, "list")
	stack.AddNamed(emptyLabel, "empty")

	root := gtk.NewBox(gtk.OrientationVertical, 8)
	root.AddCSSClass("clipgo-root")
	root.Append(headerBox)
	root.Append(pausedBanner)
	if notice := clip.SessionNotice(); notice != "" {
		noticeBanner := gtk.NewLabel(notice)
		noticeBanner.AddCSSClass("clipgo-paused-banner")
		noticeBanner.SetXAlign(0)
		noticeBanner.SetWrap(true)
		root.Append(noticeBanner)
	}
	root.Append(stack)

	win.SetContent(root)

	w := &Window{
		win:          win,
		store:        st,
		clip:         clip,
		cfg:          cfg,
		cfgPath:      cfgPath,
		search:       search,
		pauseBtn:     pauseBtn,
		pausedBanner: pausedBanner,
		listBox:      listBox,
		stack:        stack,
	}

	w.connectEvents(clearBtn, prefsBtn)
	w.Refresh()
	return w
}

func installCSS() {
	display := gdk.DisplayGetDefault()
	if display == nil {
		return
	}
	provider := gtk.NewCSSProvider()
	provider.LoadFromString(appCSS)
	gtk.StyleContextAddProviderForDisplay(display, provider, gtk.STYLE_PROVIDER_PRIORITY_APPLICATION)
}

func (w *Window) connectEvents(clearBtn, prefsBtn *gtk.Button) {
	w.search.ConnectSearchChanged(func() {
		w.Refresh()
	})
	w.search.ConnectStopSearch(func() {
		if w.prefsOpen {
			return
		}
		w.win.Hide()
	})
	w.search.ConnectActivate(func() {
		w.activateSelectedOrFirst()
	})

	prefsBtn.ConnectClicked(func() {
		w.openPreferences()
	})

	clearBtn.ConnectClicked(func() {
		if err := w.store.ClearUnpinned(); err != nil {
			fmt.Fprintf(os.Stderr, "clipgo: clear failed: %v\n", err)
			return
		}
		w.Refresh()
	})

	w.pauseBtn.ConnectToggled(func() {
		active := w.pauseBtn.Active()
		w.clip.SetPaused(active)
		w.pausedBanner.SetVisible(active)
		if active {
			w.pauseBtn.AddCSSClass("clipgo-pause-active")
			w.pauseBtn.SetTooltipText("Reanudar captura")
		} else {
			w.pauseBtn.RemoveCSSClass("clipgo-pause-active")
			w.pauseBtn.SetTooltipText("Pausar captura (modo privado)")
		}
	})

	w.listBox.ConnectRowActivated(func(row *gtk.ListBoxRow) {
		if row == nil {
			return
		}
		w.activateIndex(row.Index())
	})

	keyCtrl := gtk.NewEventControllerKey()
	keyCtrl.ConnectKeyPressed(func(keyval, _ uint, _ gdk.ModifierType) bool {
		switch keyval {
		case gdk.KEY_Escape:
			if w.prefsOpen {
				return false
			}
			w.win.Hide()
			return true
		case gdk.KEY_Down:
			if w.search.HasFocus() {
				if row := w.listBox.RowAtIndex(0); row != nil {
					w.listBox.SelectRow(row)
					row.GrabFocus()
					return true
				}
			}
		case gdk.KEY_Return, gdk.KEY_KP_Enter:
			if w.search.HasFocus() {
				w.activateSelectedOrFirst()
				return true
			}
		case gdk.KEY_Delete:
			if !w.search.HasFocus() {
				if row := w.listBox.SelectedRow(); row != nil {
					idx := row.Index()
					if idx >= 0 && idx < len(w.items) {
						if err := w.store.Delete(w.items[idx].ID); err != nil {
							fmt.Fprintf(os.Stderr, "clipgo: delete failed: %v\n", err)
						}
						w.Refresh()
						return true
					}
				}
			}
		}
		return false
	})
	w.win.AddController(keyCtrl)

	w.win.NotifyProperty("is-active", func() {
		if !w.prefsOpen && !w.win.IsActive() && w.win.IsVisible() && time.Since(w.lastShown) > 250*time.Millisecond {
			w.win.Hide()
		}
	})
}

func (w *Window) IsVisible() bool {
	return w.win.IsVisible()
}

func (w *Window) Toggle() {
	if w.win.IsVisible() && w.win.IsActive() {
		w.win.Hide()
		return
	}
	_, _ = w.store.PruneExpired()
	w.search.SetText("")
	w.Refresh()
	w.clip.CaptureActiveWindow()
	w.lastShown = time.Now()
	w.win.Present()
	w.search.GrabFocus()
	go func() {
		time.Sleep(25 * time.Millisecond)
		w.clip.MoveWindowNearCursor("ClipGo", 380, 500)
	}()
}

func (w *Window) Refresh() {
	w.items = w.store.List(w.search.Text())
	w.listBox.RemoveAll()

	if len(w.items) == 0 {
		w.stack.SetVisibleChildName("empty")
		return
	}

	for _, item := range w.items {
		w.listBox.Append(w.buildRow(item))
	}
	if first := w.listBox.RowAtIndex(0); first != nil {
		w.listBox.SelectRow(first)
	}
	w.stack.SetVisibleChildName("list")
}

func (w *Window) buildRow(item store.Item) *gtk.Box {
	row := gtk.NewBox(gtk.OrientationHorizontal, 8)

	content := gtk.NewBox(gtk.OrientationVertical, 4)
	content.SetHExpand(true)
	content.SetVAlign(gtk.AlignCenter)

	if item.Kind == store.KindImage {
		if imgPath, err := w.store.ImageFilePath(item); err == nil {
			pic := gtk.NewPictureForFilename(imgPath)
			pic.SetContentFit(gtk.ContentFitContain)
			pic.SetCanShrink(true)
			pic.SetSizeRequest(-1, 96)
			pic.SetHAlign(gtk.AlignStart)
			content.Append(pic)
		}
		meta := gtk.NewLabel(fmt.Sprintf("Imagen · %d×%d · %s", item.Width, item.Height, relativeTime(item.CreatedAt)))
		meta.SetXAlign(0)
		meta.AddCSSClass("dim-label")
		meta.AddCSSClass("clipgo-meta")
		content.Append(meta)
	} else {
		previewText, lineCount := formatPreview(item.Text)
		preview := gtk.NewLabel(previewText)
		preview.SetXAlign(0)
		preview.SetHExpand(true)
		preview.SetWrap(true)
		preview.SetWrapMode(pango.WrapWordChar)
		preview.SetLines(3)
		preview.SetEllipsize(pango.EllipsizeEnd)
		content.Append(preview)

		metaParts := make([]string, 0, 3)
		if item.Pinned {
			metaParts = append(metaParts, "Fijado")
		}
		if lineCount > 1 {
			metaParts = append(metaParts, fmt.Sprintf("%d líneas", lineCount))
		}
		metaParts = append(metaParts, relativeTime(item.CreatedAt))
		meta := gtk.NewLabel(strings.Join(metaParts, " · "))
		meta.SetXAlign(0)
		meta.AddCSSClass("dim-label")
		meta.AddCSSClass("clipgo-meta")
		content.Append(meta)
	}

	actions := gtk.NewBox(gtk.OrientationHorizontal, 2)
	actions.SetVAlign(gtk.AlignCenter)

	id := item.ID
	pinBtn := gtk.NewButtonFromIconName("view-pin-symbolic")
	pinBtn.SetHasFrame(false)
	pinBtn.SetCanFocus(false)
	if item.Pinned {
		pinBtn.AddCSSClass("clipgo-pin-active")
		pinBtn.SetTooltipText("Desfijar")
	} else {
		pinBtn.SetTooltipText("Fijar")
	}
	pinBtn.ConnectClicked(func() {
		if _, err := w.store.TogglePin(id); err != nil {
			fmt.Fprintf(os.Stderr, "clipgo: pin failed: %v\n", err)
			return
		}
		w.Refresh()
	})

	delBtn := gtk.NewButtonFromIconName("edit-delete-symbolic")
	delBtn.SetHasFrame(false)
	delBtn.SetCanFocus(false)
	delBtn.SetTooltipText("Eliminar")
	delBtn.ConnectClicked(func() {
		if err := w.store.Delete(id); err != nil {
			fmt.Fprintf(os.Stderr, "clipgo: delete failed: %v\n", err)
			return
		}
		w.Refresh()
	})

	actions.Append(pinBtn)
	actions.Append(delBtn)

	row.Append(content)
	row.Append(actions)
	return row
}

func (w *Window) activateSelectedOrFirst() {
	if row := w.listBox.SelectedRow(); row != nil {
		w.activateIndex(row.Index())
		return
	}
	w.activateIndex(0)
}

func (w *Window) activateIndex(idx int) {
	if idx < 0 || idx >= len(w.items) {
		return
	}
	item := w.items[idx]
	w.win.Hide()
	if err := w.clip.CopyAndPaste(item, true); err != nil {
		fmt.Fprintf(os.Stderr, "clipgo: copy failed: %v\n", err)
	}
}

func formatPreview(s string) (string, int) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	if len(lines) > 1 {
		return strings.Join(lines, " ↵ "), len(lines)
	}
	return s, 1
}

func relativeTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "ahora"
	case d < time.Hour:
		return fmt.Sprintf("hace %d min", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("hace %d h", int(d.Hours()))
	default:
		return fmt.Sprintf("hace %d d", int(d.Hours()/24))
	}
}
