package shortcut

import "testing"

func TestAddKeybindingPath(t *testing.T) {
	const target = "/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/clipgo/"

	if got := addKeybindingPath("@as []\n", target); got != "['"+target+"']" {
		t.Fatalf("from empty got %q", got)
	}

	existing := "['/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/custom0/']"
	want := "['/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/custom0/', '" + target + "']"
	if got := addKeybindingPath(existing, target); got != want {
		t.Fatalf("append got %q, want %q", got, want)
	}

	// Idempotent if already present.
	if got := addKeybindingPath(want, target); got != want {
		t.Fatalf("idempotent got %q, want %q", got, want)
	}
}

func TestRemoveKeybindingPath(t *testing.T) {
	const target = "/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/clipgo/"

	if got := removeKeybindingPath("['"+target+"']\n", target); got != "@as []" {
		t.Fatalf("remove last got %q, want @as []", got)
	}

	both := "['/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/custom0/', '" + target + "']"
	want := "['/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/custom0/']"
	if got := removeKeybindingPath(both, target); got != want {
		t.Fatalf("remove one got %q, want %q", got, want)
	}
}

func TestTrayBindingForShortcut(t *testing.T) {
	if got := trayBindingForShortcut("<Super>v"); got != "['<Super>m']" {
		t.Fatalf("Super+V got %q, want ['<Super>m']", got)
	}
	for _, b := range []string{"<Control><Alt>v", "<Alt>v", "<Super><Shift>v"} {
		if got := trayBindingForShortcut(b); got != "['<Super>v', '<Super>m']" {
			t.Fatalf("%s got %q, want ['<Super>v', '<Super>m']", b, got)
		}
	}
}
