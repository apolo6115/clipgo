package clipboard

import "testing"

func TestPasteShortcutForWMClass(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "gnome-terminal",
			in:   `WM_CLASS(STRING) = "gnome-terminal-server", "Gnome-terminal"`,
			want: "ctrl+shift+v",
		},
		{
			name: "kitty",
			in:   `WM_CLASS(STRING) = "kitty", "kitty"`,
			want: "ctrl+shift+v",
		},
		{
			name: "alacritty",
			in:   `WM_CLASS(STRING) = "Alacritty", "Alacritty"`,
			want: "ctrl+shift+v",
		},
		{
			name: "firefox",
			in:   `WM_CLASS(STRING) = "Navigator", "firefox"`,
			want: "ctrl+v",
		},
		{
			name: "antigravity",
			in:   `WM_CLASS(STRING) = "antigravity", "antigravity"`,
			want: "ctrl+v",
		},
		{
			name: "empty or malformed",
			in:   `WM_CLASS: not found.`,
			want: "ctrl+v",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := pasteShortcutForWMClass(tc.in); got != tc.want {
				t.Fatalf("pasteShortcutForWMClass(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestParseMouseLocation(t *testing.T) {
	x, y, ok := parseMouseLocation("X=238\nY=244\nSCREEN=0\nWINDOW=56623108\n")
	if !ok || x != 238 || y != 244 {
		t.Fatalf("got (%d, %d, %v), want (238, 244, true)", x, y, ok)
	}
	if _, _, ok := parseMouseLocation("X=abc\nY=10"); ok {
		t.Fatalf("expected invalid mouse location to fail")
	}
}

func TestParseDisplayGeometry(t *testing.T) {
	w, h, ok := parseDisplayGeometry("1920 1080\n")
	if !ok || w != 1920 || h != 1080 {
		t.Fatalf("got (%d, %d, %v), want (1920, 1080, true)", w, h, ok)
	}
	if _, _, ok := parseDisplayGeometry("0 1080"); ok {
		t.Fatalf("expected zero width to fail")
	}
}

func TestClampWindowPos(t *testing.T) {
	// Center of 1920x1080 screen
	x, y := clampWindowPos(500, 400, 380, 500, 1920, 1080)
	if x != 512 || y != 412 {
		t.Fatalf("center got (%d, %d), want (512, 412)", x, y)
	}

	// Top-left corner clamps to margin 16
	x, y = clampWindowPos(0, 0, 380, 500, 1920, 1080)
	if x != 16 || y != 16 {
		t.Fatalf("top-left got (%d, %d), want (16, 16)", x, y)
	}

	// Bottom-right corner clamps within screen minus window and margin
	x, y = clampWindowPos(1910, 1070, 380, 500, 1920, 1080)
	if x != 1524 || y != 564 {
		t.Fatalf("bottom-right got (%d, %d), want (1524, 564)", x, y)
	}

	// Tiny screen falls back to 0
	x, y = clampWindowPos(100, 100, 380, 500, 300, 300)
	if x != 0 || y != 0 {
		t.Fatalf("tiny screen got (%d, %d), want (0, 0)", x, y)
	}
}

func TestShouldAutoPasteTarget(t *testing.T) {
	if !shouldAutoPasteTarget("123", "123") {
		t.Fatalf("expected matching window IDs to allow paste")
	}
	if shouldAutoPasteTarget("123", "456") {
		t.Fatalf("expected changed window ID to skip paste")
	}
	if !shouldAutoPasteTarget("", "456") {
		t.Fatalf("expected unknown expected window ID to allow paste")
	}
	if !shouldAutoPasteTarget("123", "") {
		t.Fatalf("expected unknown active window ID to allow paste")
	}
}
