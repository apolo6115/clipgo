package shortcut

import (
	"fmt"
	"os/exec"
	"strings"
)

const (
	customBindingsSchema = "org.gnome.settings-daemon.plugins.media-keys"
	customBindingsKey    = "custom-keybindings"
	clipgoBindingPath    = "/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/clipgo/"
	clipgoBindingSchema  = "org.gnome.settings-daemon.plugins.media-keys.custom-keybinding:" + clipgoBindingPath
	traySchema           = "org.gnome.shell.keybindings"
	trayKey              = "toggle-message-tray"
)

// SetupGNOME binds the default <Super>v shortcut to binaryPath in GNOME.
func SetupGNOME(binaryPath string) error {
	return ApplyGNOME(binaryPath, "<Super>v")
}

// ApplyGNOME configures binaryPath on binding in GNOME and restores <Super>v
// on the notification tray whenever another shortcut is selected.
func ApplyGNOME(binaryPath, binding string) error {
	if _, err := exec.LookPath("gsettings"); err != nil {
		return fmt.Errorf("gsettings no encontrado: %w", err)
	}
	if binding == "" {
		binding = "<Super>v"
	}

	if err := runGSettings("set", traySchema, trayKey, trayBindingForShortcut(binding)); err != nil {
		return err
	}

	current, err := exec.Command("gsettings", "get", customBindingsSchema, customBindingsKey).Output()
	if err != nil {
		return fmt.Errorf("leer custom-keybindings: %w", err)
	}

	updated := addKeybindingPath(string(current), clipgoBindingPath)
	if err := runGSettings("set", customBindingsSchema, customBindingsKey, updated); err != nil {
		return err
	}

	if err := runGSettings("set", clipgoBindingSchema, "name", "ClipGo"); err != nil {
		return err
	}
	if err := runGSettings("set", clipgoBindingSchema, "command", binaryPath); err != nil {
		return err
	}
	return runGSettings("set", clipgoBindingSchema, "binding", binding)
}

func trayBindingForShortcut(binding string) string {
	if binding == "<Super>v" {
		return "['<Super>m']"
	}
	return "['<Super>v', '<Super>m']"
}

// RemoveGNOME removes the ClipGo custom keybinding and restores GNOME's default <Super>v.
func RemoveGNOME() error {
	if _, err := exec.LookPath("gsettings"); err != nil {
		return fmt.Errorf("gsettings no encontrado: %w", err)
	}

	if current, err := exec.Command("gsettings", "get", customBindingsSchema, customBindingsKey).Output(); err == nil {
		updated := removeKeybindingPath(string(current), clipgoBindingPath)
		_ = runGSettings("set", customBindingsSchema, customBindingsKey, updated)
	}

	_ = runGSettings("reset", clipgoBindingSchema, "name")
	_ = runGSettings("reset", clipgoBindingSchema, "command")
	_ = runGSettings("reset", clipgoBindingSchema, "binding")

	return runGSettings("set", traySchema, trayKey, "['<Super>v', '<Super>m']")
}

func runGSettings(args ...string) error {
	if out, err := exec.Command("gsettings", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("gsettings %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

func parseGVariantList(raw string) []string {
	s := strings.TrimSpace(raw)
	if s == "" || strings.HasPrefix(s, "@as") {
		return nil
	}
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	if strings.TrimSpace(s) == "" {
		return nil
	}

	var out []string
	for _, part := range strings.Split(s, ",") {
		item := strings.TrimSpace(part)
		item = strings.Trim(item, `'`)
		item = strings.Trim(item, `"`)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func formatGVariantList(items []string) string {
	if len(items) == 0 {
		return "@as []"
	}
	quoted := make([]string, len(items))
	for i, it := range items {
		quoted[i] = "'" + it + "'"
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

func addKeybindingPath(raw, target string) string {
	items := parseGVariantList(raw)
	for _, it := range items {
		if it == target {
			return formatGVariantList(items)
		}
	}
	items = append(items, target)
	return formatGVariantList(items)
}

func removeKeybindingPath(raw, target string) string {
	items := parseGVariantList(raw)
	kept := make([]string, 0, len(items))
	for _, it := range items {
		if it != target {
			kept = append(kept, it)
		}
	}
	return formatGVariantList(kept)
}
