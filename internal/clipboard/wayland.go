package clipboard

import (
	"bufio"
	"bytes"
	"context"
	"image/png"
	"os/exec"
	"slices"
	"strings"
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

	typesOut, err := exec.Command("wl-paste", "--list-types").Output()
	if err != nil {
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
		data, err := exec.Command("wl-paste", "--type", "image/png").Output()
		if err != nil || len(data) == 0 || m.isSuppressed(sha256Hex(data)) {
			return
		}
		w, h := decodePNGSize(data)
		if _, changed, err := m.store.AddImage(data, w, h); err == nil && changed && m.onChange != nil {
			m.onChange()
		}
		return
	}

	data, err := exec.Command("wl-paste", "--no-newline").Output()
	if err != nil || len(data) == 0 || m.isSuppressed(sha256Hex(data)) {
		return
	}
	if _, changed, err := m.store.AddText(string(data)); err == nil && changed && m.onChange != nil {
		m.onChange()
	}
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
