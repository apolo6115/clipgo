package ui

import (
	"fmt"
	"os"
	"slices"

	"github.com/apolo6115/clipgo/internal/config"
	"github.com/apolo6115/clipgo/internal/shortcut"
	"github.com/diamondburned/gotk4-adwaita/pkg/adw"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

var (
	expireDaysOptions = []int{0, 1, 7, 30}
	expireDaysLabels  = []string{"Nunca", "1 día", "7 días", "30 días"}
	shortcutLabels    = []string{"Super + V", "Ctrl + Alt + V", "Alt + V", "Super + Shift + V"}
)

func (w *Window) openPreferences() {
	if w.prefsOpen {
		return
	}
	w.prefsOpen = true

	dlg := adw.NewPreferencesDialog()
	dlg.SetSearchEnabled(false)

	page := adw.NewPreferencesPage()

	storageGroup := adw.NewPreferencesGroup()
	storageGroup.SetTitle("Almacenamiento y límites")

	maxItemsRow := adw.NewSpinRowWithRange(float64(config.MinUnpinned), float64(config.MaxUnpinned), 5)
	maxItemsRow.SetTitle("Máximo de elementos")
	maxItemsRow.SetSubtitle("No incluye elementos fijados")
	maxItemsRow.SetValue(float64(w.cfg.MaxUnpinned))
	storageGroup.Add(maxItemsRow)

	saveImagesRow := adw.NewSwitchRow()
	saveImagesRow.SetTitle("Guardar imágenes")
	saveImagesRow.SetActive(w.cfg.SaveImages)
	storageGroup.Add(saveImagesRow)

	maxTextRow := adw.NewSpinRowWithRange(float64(config.MinTextKB), float64(config.MaxTextKB), 64)
	maxTextRow.SetTitle("Tamaño máximo de texto (KB)")
	maxTextRow.SetValue(float64(w.cfg.MaxTextKB))
	storageGroup.Add(maxTextRow)

	maxImageRow := adw.NewSpinRowWithRange(float64(config.MinImageMB), float64(config.MaxImageMB), 1)
	maxImageRow.SetTitle("Tamaño máximo de imagen (MB)")
	maxImageRow.SetValue(float64(w.cfg.MaxImageMB))
	storageGroup.Add(maxImageRow)

	expireRow := adw.NewComboRow()
	expireRow.SetTitle("Auto-expirar no fijados")
	expireRow.SetSubtitle("Los elementos fijados nunca expiran")
	expireRow.SetModel(gtk.NewStringList(expireDaysLabels))
	expireIdx := slices.Index(expireDaysOptions, w.cfg.ExpireDays)
	if expireIdx < 0 {
		expireIdx = 0
	}
	expireRow.SetSelected(uint(expireIdx))
	storageGroup.Add(expireRow)

	behaviorGroup := adw.NewPreferencesGroup()
	behaviorGroup.SetTitle("Comportamiento y privacidad")

	shortcutRow := adw.NewComboRow()
	shortcutRow.SetTitle("Atajo de teclado (GNOME)")
	shortcutRow.SetSubtitle("Restaura Super + V en notificaciones si eliges otro")
	shortcutRow.SetModel(gtk.NewStringList(shortcutLabels))
	shortcutIdx := slices.Index(config.ValidShortcuts, w.cfg.Shortcut)
	if shortcutIdx < 0 {
		shortcutIdx = 0
	}
	shortcutRow.SetSelected(uint(shortcutIdx))
	behaviorGroup.Add(shortcutRow)

	autoPasteRow := adw.NewSwitchRow()
	autoPasteRow.SetTitle("Pegado automático (X11)")
	autoPasteRow.SetSubtitle("Envía Ctrl+V / Ctrl+Shift+V al seleccionar")
	autoPasteRow.SetActive(w.cfg.AutoPaste)
	behaviorGroup.Add(autoPasteRow)

	nearCursorRow := adw.NewSwitchRow()
	nearCursorRow.SetTitle("Abrir cerca del cursor (X11)")
	nearCursorRow.SetActive(w.cfg.OpenNearCursor)
	behaviorGroup.Add(nearCursorRow)

	ignorePwRow := adw.NewSwitchRow()
	ignorePwRow.SetTitle("Ignorar gestores de contraseñas")
	ignorePwRow.SetSubtitle("Omite copias marcadas como sensibles")
	ignorePwRow.SetActive(w.cfg.IgnorePasswordManagers)
	behaviorGroup.Add(ignorePwRow)

	page.Add(storageGroup)
	page.Add(behaviorGroup)
	dlg.Add(page)

	maxItemsRow.NotifyProperty("value", func() {
		w.updateConfig(func(c *config.Config) { c.MaxUnpinned = int(maxItemsRow.Value()) })
	})
	saveImagesRow.NotifyProperty("active", func() {
		w.updateConfig(func(c *config.Config) { c.SaveImages = saveImagesRow.Active() })
	})
	maxTextRow.NotifyProperty("value", func() {
		w.updateConfig(func(c *config.Config) { c.MaxTextKB = int(maxTextRow.Value()) })
	})
	maxImageRow.NotifyProperty("value", func() {
		w.updateConfig(func(c *config.Config) { c.MaxImageMB = int(maxImageRow.Value()) })
	})
	expireRow.NotifyProperty("selected", func() {
		idx := int(expireRow.Selected())
		if idx >= 0 && idx < len(expireDaysOptions) {
			w.updateConfig(func(c *config.Config) { c.ExpireDays = expireDaysOptions[idx] })
		}
	})
	shortcutRow.NotifyProperty("selected", func() {
		idx := int(shortcutRow.Selected())
		if idx < 0 || idx >= len(config.ValidShortcuts) {
			return
		}
		binding := config.ValidShortcuts[idx]
		if binding == w.cfg.Shortcut {
			return
		}
		w.updateConfig(func(c *config.Config) { c.Shortcut = binding })
		if exe, err := os.Executable(); err == nil {
			if err := shortcut.ApplyGNOME(exe, binding); err != nil {
				fmt.Fprintf(os.Stderr, "clipgo: apply shortcut failed: %v\n", err)
			}
		}
	})
	autoPasteRow.NotifyProperty("active", func() {
		w.updateConfig(func(c *config.Config) { c.AutoPaste = autoPasteRow.Active() })
	})
	nearCursorRow.NotifyProperty("active", func() {
		w.updateConfig(func(c *config.Config) { c.OpenNearCursor = nearCursorRow.Active() })
	})
	ignorePwRow.NotifyProperty("active", func() {
		w.updateConfig(func(c *config.Config) { c.IgnorePasswordManagers = ignorePwRow.Active() })
	})

	dlg.ConnectClosed(func() {
		w.prefsOpen = false
		w.Refresh()
	})

	dlg.Present(w.win)
}

func (w *Window) updateConfig(mutate func(*config.Config)) {
	mutate(&w.cfg)
	w.cfg = config.Normalize(w.cfg)

	if err := w.store.UpdateLimits(w.cfg.MaxUnpinned, w.cfg.MaxTextKB*1024, w.cfg.MaxImageMB*1024*1024, w.cfg.ExpireDays); err != nil {
		fmt.Fprintf(os.Stderr, "clipgo: update limits failed: %v\n", err)
	}
	w.clip.ApplyConfig(w.cfg)
	if w.cfgPath != "" {
		if err := config.Save(w.cfgPath, w.cfg); err != nil {
			fmt.Fprintf(os.Stderr, "clipgo: save config failed: %v\n", err)
		}
	}
	w.Refresh()
}
