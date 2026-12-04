package main

import (
	"fmt"
	"os"

	"github.com/apolo6115/clipgo/internal/clipboard"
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
		case "--daemon":
			daemonMode = true
		}
	}

	app := adw.NewApplication(appID, gio.ApplicationFlagsNone)

	var win *ui.Window
	var firstActivate = true

	app.ConnectStartup(func() {
		app.Hold()

		dir, err := store.DefaultDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "clipgo: %v\n", err)
			app.Quit()
			return
		}
		st, err := store.Open(dir, store.DefaultMaxUnpinned)
		if err != nil {
			fmt.Fprintf(os.Stderr, "clipgo: open store: %v\n", err)
			app.Quit()
			return
		}

		display := gdk.DisplayGetDefault()
		if display == nil {
			fmt.Fprintln(os.Stderr, "clipgo: no display available")
			app.Quit()
			return
		}

		clipMgr := clipboard.New(display.Clipboard(), st, func() {
			glib.IdleAdd(func() {
				if win != nil && win.IsVisible() {
					win.Refresh()
				}
			})
		})

		win = ui.NewWindow(&app.Application, st, clipMgr)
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
