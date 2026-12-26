package clipboard

import (
	"bufio"
	"bytes"
	"context"
	"image/png"
	"io"
	"os/exec"
	"slices"
	"strings"
	"time"
)

const (
	wlPasteTimeout   = 2 * time.Second
	maxMIMETypeBytes = 64 * 1024
)

func detectSession(sessionType, waylandDisplay string) Session {
	st := strings.TrimSpace(sessionType)
	if strings.EqualFold(st, "wayland") || (st == "" && strings.TrimSpace(waylandDisplay) != "") {
		return SessionWayland
	}
	return SessionX11
}

func waylandToolsAvailable() bool {
	if _, err := exec.LookPath("wl-paste"); err != nil {
		return false
	}
	if _, err := exec.LookPath("wl-copy"); err != nil {
		return false
	}
	return true
}

func (m *Manager) startWaylandWatcher(ctx context.Context) {
	cmd := exec.CommandContext(ctx, "wl-paste", "--watch", "echo", "changed")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return
	}
	if err := cmd.Start(); err != nil {
		return
	}

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		if ctx.Err() != nil {
			break
		}
		m.captureWayland()
	}
	_ = cmd.Wait()
}

func (m *Manager) captureWayland() {
	if m.IsPaused() {
		return
	}
	saveImages, _, _, ignorePW := m.snapshotSettings()
	maxTextBytes, maxImageBytes := m.snapshotLimits()

	typesOut, overLimit, err := runCommandLimited(wlPasteTimeout, maxMIMETypeBytes, "wl-paste", "--list-types")
	if err != nil || overLimit {
		return
	}
	mimes := parseMIMELines(string(typesOut))
	if ignorePW && hasAnyMIMEList(mimes, sensitiveMIMETypes) {
		return
	}

	if hasAnyMIMEList(mimes, imageMIMETypes) {
		if !saveImages {
			return
		}
		data, overLimit, err := runCommandLimited(wlPasteTimeout, int64(maxImageBytes), "wl-paste", "--type", "image/png")
		if err != nil || overLimit || len(data) == 0 || m.isSuppressed(sha256Hex(data)) {
			return
		}
		w, h := decodePNGSize(data)
		if _, changed, err := m.store.AddImage(data, w, h); err == nil && changed && m.onChange != nil {
			m.onChange()
		}
		return
	}

	data, overLimit, err := runCommandLimited(wlPasteTimeout, int64(maxTextBytes), "wl-paste", "--no-newline")
	if err != nil || overLimit || len(data) == 0 || m.isSuppressed(sha256Hex(data)) {
		return
	}
	if _, changed, err := m.store.AddText(string(data)); err == nil && changed && m.onChange != nil {
		m.onChange()
	}
}

func runCommandLimited(timeout time.Duration, maxBytes int64, name string, args ...string) ([]byte, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, false, err
	}
	if err := cmd.Start(); err != nil {
		return nil, false, err
	}

	data, overLimit, readErr := readLimited(stdout, maxBytes)
	if overLimit {
		cancel()
		_ = cmd.Wait()
		return nil, true, nil
	}
	waitErr := cmd.Wait()
	if readErr != nil {
		return nil, false, readErr
	}
	if waitErr != nil {
		return nil, false, waitErr
	}
	return data, false, nil
}

func readLimited(r io.Reader, maxBytes int64) ([]byte, bool, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, false, err
	}
	if int64(len(data)) > maxBytes {
		return nil, true, nil
	}
	return data, false, nil
}

func parseMIMELines(out string) []string {
	var mimes []string
	for _, line := range strings.Split(out, "\n") {
		if m := strings.TrimSpace(line); m != "" {
			mimes = append(mimes, m)
		}
	}
	return mimes
}

func hasAnyMIMEList(mimes, targets []string) bool {
	for _, target := range targets {
		if slices.Contains(mimes, target) {
			return true
		}
	}
	return false
}

func decodePNGSize(data []byte) (int, int) {
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}
