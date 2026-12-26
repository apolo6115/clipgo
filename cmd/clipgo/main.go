package main

import (
	"fmt"
	"os"

	"github.com/apolo6115/clipgo/internal/clipboard"
	"github.com/apolo6115/clipgo/internal/config"
	"github.com/apolo6115/clipgo/internal/shortcut"
	"github.com/apolo6115/clipgo/internal/store"
	"github.com/apolo6115/clipgo/internal/ui"
	"github.com/diamondburned/gotk4-adwaita/pkg/adw"
	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
)

const appID = "dev.clipgo.ClipGo"

var version = "dev"

func main() {
	daemonMode := false
	for _, arg := range os.Args[1:] {
		switch arg {
		case "--version", "-v":
			fmt.Printf("clipgo %s\n", version)
			os.Exit(0)
		case "--setup-shortcut":
			exe, err := os.Executable()
			if err != nil {
				fmt.Fprintf(os.Stderr, "clipgo: %v\n", err)
				os.Exit(1)
			}
			cfg := config.Default()
			if cfgPath, err := config.DefaultPath(); err == nil {
				if loaded, err := config.Load(cfgPath); err == nil {
					cfg = loaded
				}
			}
			if err := shortcut.ApplyGNOME(exe, cfg.Shortcut); err != nil {
				fmt.Fprintf(os.Stderr, "clipgo: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Atajo %s configurado para %s\n", cfg.Shortcut, exe)
			os.Exit(0)
		case "--remove-shortcut":
			if err := shortcut.RemoveGNOME(); err != nil {
				fmt.Fprintf(os.Stderr, "clipgo: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("Atajo Super + V restaurado en GNOME.")
			os.Exit(0)
		case "--daemon":
			daemonMode = true
		}
	}

	app := adw.NewApplication(appID, gio.ApplicationFlagsNone)

	var win *ui.Window
	var clipMgr *clipboard.Manager
	var firstActivate = true

	app.ConnectStartup(func() {
		app.Hold()

		cfgPath, err := config.DefaultPath()
		cfg := config.Default()
		if err != nil {
			fmt.Fprintf(os.Stderr, "clipgo: config path: %v\n", err)
		} else if loaded, err := config.Load(cfgPath); err != nil {
			fmt.Fprintf(os.Stderr, "clipgo: load config: %v (using defaults)\n", err)
		} else {
			cfg = loaded
		}

		dir, err := store.DefaultDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "clipgo: %v\n", err)
			app.Quit()
			return
		}
		st, err := store.Open(dir, cfg.MaxUnpinned)
		if err != nil {
			fmt.Fprintf(os.Stderr, "clipgo: open store: %v\n", err)
			app.Quit()
			return
		}
		if err := st.UpdateLimits(cfg.MaxUnpinned, cfg.MaxTextKB*1024, cfg.MaxImageMB*1024*1024, cfg.ExpireDays); err != nil {
			fmt.Fprintf(os.Stderr, "clipgo: apply limits: %v\n", err)
		}

		display := gdk.DisplayGetDefault()
		if display == nil {
			fmt.Fprintln(os.Stderr, "clipgo: no display available")
			app.Quit()
			return
		}

		clipMgr = clipboard.New(display.Clipboard(), st, func() {
			glib.IdleAdd(func() {
				if win != nil && win.IsVisible() {
					win.Refresh()
				}
			})
		})
		clipMgr.ApplyConfig(cfg)

		win = ui.NewWindow(&app.Application, st, clipMgr, cfg, cfgPath)
	})

	app.ConnectShutdown(func() {
		if clipMgr != nil {
			clipMgr.Close()
		}
	})

	app.ConnectActivate(func() {
		if win == nil {
			return
		}
		if firstActivate && daemonMode {
			firstActivate = false
			return
		}
		firstActivate = false
		win.Toggle()
	})

	os.Exit(app.Run([]string{os.Args[0]}))
}
