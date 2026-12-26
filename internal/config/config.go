package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	MinUnpinned     = 10
	MaxUnpinned     = 500
	MinTextKB       = 64
	MaxTextKB       = 2048
	MinImageMB      = 1
	MaxImageMB      = 25
	DefaultShortcut = "<Super>v"
)

var (
	validExpireDays = []int{0, 1, 7, 30}
	ValidShortcuts  = []string{"<Super>v", "<Control><Alt>v", "<Alt>v", "<Super><Shift>v"}
)

// Config stores user-configurable limits and behavior preferences.
type Config struct {
	MaxUnpinned            int    `json:"max_unpinned"`
	MaxTextKB              int    `json:"max_text_kb"`
	MaxImageMB             int    `json:"max_image_mb"`
	SaveImages             bool   `json:"save_images"`
	ExpireDays             int    `json:"expire_days"`
	Shortcut               string `json:"shortcut"`
	AutoPaste              bool   `json:"auto_paste"`
	OpenNearCursor         bool   `json:"open_near_cursor"`
	IgnorePasswordManagers bool   `json:"ignore_password_managers"`
}

func Default() Config {
	return Config{
		MaxUnpinned:            50,
		MaxTextKB:              512,
		MaxImageMB:             10,
		SaveImages:             true,
		ExpireDays:             0,
		Shortcut:               DefaultShortcut,
		AutoPaste:              true,
		OpenNearCursor:         true,
		IgnorePasswordManagers: true,
	}
}

func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve config directory: %w", err)
	}
	return filepath.Join(dir, "clipgo", "config.json"), nil
}

// Normalize clamps numeric limits and snaps ExpireDays to supported values.
func Normalize(cfg Config) Config {
	cfg.MaxUnpinned = clamp(cfg.MaxUnpinned, MinUnpinned, MaxUnpinned)
	cfg.MaxTextKB = clamp(cfg.MaxTextKB, MinTextKB, MaxTextKB)
	cfg.MaxImageMB = clamp(cfg.MaxImageMB, MinImageMB, MaxImageMB)
	if !slices.Contains(validExpireDays, cfg.ExpireDays) {
		cfg.ExpireDays = 0
	}
	if !slices.Contains(ValidShortcuts, cfg.Shortcut) {
		cfg.Shortcut = DefaultShortcut
	}
	return cfg
}

// Load reads config JSON on top of defaults so omitted booleans stay enabled.
func Load(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, fmt.Errorf("read config: %w", err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return cfg, nil
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Default(), fmt.Errorf("decode config: %w", err)
	}
	return Normalize(cfg), nil
}

// Save writes normalized config atomically with 0600 permissions.
func Save(path string, cfg Config) error {
	cfg = Normalize(cfg)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return fmt.Errorf("chmod config directory: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	data = append(data, '\n')

	f, err := os.CreateTemp(dir, ".clipgo-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

func clamp(v, minVal, maxVal int) int {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}
