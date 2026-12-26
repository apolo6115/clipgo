package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMissingReturnsDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg != Default() {
		t.Fatalf("got %+v, want %+v", cfg, Default())
	}
}

func TestLoadPartialPreservesBooleanDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"max_unpinned": 120, "auto_paste": false}`), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.MaxUnpinned != 120 {
		t.Fatalf("MaxUnpinned = %d, want 120", cfg.MaxUnpinned)
	}
	if cfg.AutoPaste {
		t.Fatalf("expected AutoPaste=false")
	}
	if !cfg.SaveImages || !cfg.OpenNearCursor || !cfg.IgnorePasswordManagers {
		t.Fatalf("expected omitted booleans to stay true: %+v", cfg)
	}
}

func TestNormalizeClampsValues(t *testing.T) {
	got := Normalize(Config{
		MaxUnpinned: 9999,
		MaxTextKB:   1,
		MaxImageMB:  0,
		ExpireDays:  14,
		Shortcut:    "<Super>invalid",
	})
	if got.MaxUnpinned != MaxUnpinned {
		t.Fatalf("MaxUnpinned = %d, want %d", got.MaxUnpinned, MaxUnpinned)
	}
	if got.MaxTextKB != MinTextKB {
		t.Fatalf("MaxTextKB = %d, want %d", got.MaxTextKB, MinTextKB)
	}
	if got.MaxImageMB != MinImageMB {
		t.Fatalf("MaxImageMB = %d, want %d", got.MaxImageMB, MinImageMB)
	}
	if got.ExpireDays != 0 {
		t.Fatalf("ExpireDays = %d, want 0", got.ExpireDays)
	}
	if got.Shortcut != DefaultShortcut {
		t.Fatalf("Shortcut = %q, want %q", got.Shortcut, DefaultShortcut)
	}
}

func TestSaveAndLoadRoundTripAndPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "clipgo", "config.json")
	want := Config{
		MaxUnpinned:            75,
		MaxTextKB:              1024,
		MaxImageMB:             5,
		SaveImages:             false,
		ExpireDays:             7,
		Shortcut:               "<Control><Alt>v",
		AutoPaste:              false,
		OpenNearCursor:         true,
		IgnorePasswordManagers: false,
	}
	if err := Save(path, want); err != nil {
		t.Fatalf("Save: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("perm = %o, want 0600", info.Mode().Perm())
	}

	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestSaveTightensExistingDirectoryPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "clipgo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatalf("Chmod: %v", err)
	}
	path := filepath.Join(dir, "config.json")
	if err := Save(path, Default()); err != nil {
		t.Fatalf("Save: %v", err)
	}

	dirInfo, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("Stat dir: %v", err)
	}
	if dirInfo.Mode().Perm() != 0o700 {
		t.Fatalf("dir perm = %o, want 0700", dirInfo.Mode().Perm())
	}
	fileInfo, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat file: %v", err)
	}
	if fileInfo.Mode().Perm() != 0o600 {
		t.Fatalf("file perm = %o, want 0600", fileInfo.Mode().Perm())
	}
}
