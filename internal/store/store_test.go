package store

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAddTextDedupAndBlank(t *testing.T) {
	s, err := Open(t.TempDir(), 50)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	if _, changed, err := s.AddText("   \n\t "); err != nil || changed {
		t.Fatalf("expected blank text ignored, got changed=%v err=%v", changed, err)
	}

	first, changed, err := s.AddText("hola mundo")
	if err != nil || !changed {
		t.Fatalf("AddText first: changed=%v err=%v", changed, err)
	}
	if _, err := s.TogglePin(first.ID); err != nil {
		t.Fatalf("TogglePin: %v", err)
	}

	time.Sleep(2 * time.Millisecond)
	if _, _, err := s.AddText("segundo"); err != nil {
		t.Fatalf("AddText second: %v", err)
	}

	time.Sleep(2 * time.Millisecond)
	dup, changed, err := s.AddText("hola mundo")
	if err != nil || !changed {
		t.Fatalf("AddText dup: changed=%v err=%v", changed, err)
	}
	if !dup.Pinned {
		t.Fatalf("expected deduplicated item to preserve Pinned=true")
	}

	got := s.List("")
	if len(got) != 2 {
		t.Fatalf("expected 2 items after dedup, got %d", len(got))
	}
	if got[0].ID != first.ID {
		t.Fatalf("expected pinned deduplicated item first, got %s", got[0].ID)
	}
}

func TestAddImageAndOrphanCleanup(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir, 50)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	png := []byte("\x89PNG\r\n\x1a\nfake-png-bytes")
	item, changed, err := s.AddImage(png, 800, 600)
	if err != nil || !changed {
		t.Fatalf("AddImage: changed=%v err=%v", changed, err)
	}

	imgPath, err := s.ImageFilePath(item)
	if err != nil {
		t.Fatalf("ImageFilePath: %v", err)
	}
	info, err := os.Stat(imgPath)
	if err != nil {
		t.Fatalf("stat image: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 image permissions, got %o", info.Mode().Perm())
	}

	// Duplicate image should not create a second entry.
	if _, _, err := s.AddImage(png, 800, 600); err != nil {
		t.Fatalf("AddImage dup: %v", err)
	}
	if len(s.List("")) != 1 {
		t.Fatalf("expected 1 image after dedup, got %d", len(s.List("")))
	}

	if err := s.Delete(item.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := os.Stat(imgPath); !os.IsNotExist(err) {
		t.Fatalf("expected deleted image file to be removed, err=%v", err)
	}
}

func TestMaxUnpinnedPreservesPinned(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir, 2)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	pinned, _, err := s.AddText("fijado")
	if err != nil {
		t.Fatalf("AddText pinned: %v", err)
	}
	if _, err := s.TogglePin(pinned.ID); err != nil {
		t.Fatalf("TogglePin: %v", err)
	}

	time.Sleep(2 * time.Millisecond)
	oldImg, _, err := s.AddImage([]byte("png-1"), 100, 100)
	if err != nil {
		t.Fatalf("AddImage 1: %v", err)
	}
	time.Sleep(2 * time.Millisecond)
	if _, _, err := s.AddText("u2"); err != nil {
		t.Fatalf("AddText u2: %v", err)
	}
	time.Sleep(2 * time.Millisecond)
	if _, _, err := s.AddText("u3"); err != nil {
		t.Fatalf("AddText u3: %v", err)
	}

	got := s.List("")
	if len(got) != 3 {
		t.Fatalf("expected 1 pinned + 2 unpinned = 3 items, got %d", len(got))
	}
	if got[0].ID != pinned.ID {
		t.Fatalf("expected pinned item preserved at index 0, got %+v", got[0])
	}

	oldImgPath, _ := s.ImageFilePath(oldImg)
	if _, err := os.Stat(oldImgPath); !os.IsNotExist(err) {
		t.Fatalf("expected evicted image file to be deleted, err=%v", err)
	}
}

func TestTogglePinAndOrdering(t *testing.T) {
	s, err := Open(t.TempDir(), 50)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	a, _, _ := s.AddText("primero")
	time.Sleep(2 * time.Millisecond)
	b, _, _ := s.AddText("segundo")
	time.Sleep(2 * time.Millisecond)
	_, _, _ = s.AddText("tercero")

	if _, err := s.TogglePin(a.ID); err != nil {
		t.Fatalf("TogglePin: %v", err)
	}

	got := s.List("")
	if got[0].ID != a.ID {
		t.Fatalf("expected pinned %s first, got %s", a.ID, got[0].ID)
	}
	if got[1].Text != "tercero" || got[2].ID != b.ID {
		t.Fatalf("unexpected unpinned order: %+v", got[1:])
	}
}

func TestListSearch(t *testing.T) {
	s, err := Open(t.TempDir(), 50)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	_, _, _ = s.AddText("Configuración de Zorin OS")
	_, _, _ = s.AddText("go test ./...")
	_, _, _ = s.AddImage([]byte("img"), 1920, 1080)

	if len(s.List("ZORIN")) != 1 {
		t.Fatalf("expected case-insensitive text match")
	}
	if len(s.List("imagen")) != 1 {
		t.Fatalf("expected keyword 'imagen' match")
	}
	if len(s.List("1920x1080")) != 1 {
		t.Fatalf("expected dimension match")
	}
}

func TestClearUnpinned(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir, 50)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	pinnedImg, _, _ := s.AddImage([]byte("keep"), 10, 10)
	_, _ = s.TogglePin(pinnedImg.ID)
	unpinnedImg, _, _ := s.AddImage([]byte("drop"), 20, 20)
	_, _, _ = s.AddText("drop text")

	if err := s.ClearUnpinned(); err != nil {
		t.Fatalf("ClearUnpinned: %v", err)
	}

	got := s.List("")
	if len(got) != 1 || got[0].ID != pinnedImg.ID {
		t.Fatalf("expected only pinned image to remain, got %+v", got)
	}

	keepPath, _ := s.ImageFilePath(pinnedImg)
	if _, err := os.Stat(keepPath); err != nil {
		t.Fatalf("expected pinned image to stay on disk: %v", err)
	}
	dropPath, _ := s.ImageFilePath(unpinnedImg)
	if _, err := os.Stat(dropPath); !os.IsNotExist(err) {
		t.Fatalf("expected unpinned image to be removed, err=%v", err)
	}
}

func TestPersistenceRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s1, err := Open(dir, 50)
	if err != nil {
		t.Fatalf("Open 1: %v", err)
	}
	item, _, _ := s1.AddText("persistente")
	_, _ = s1.TogglePin(item.ID)

	info, err := os.Stat(filepath.Join(dir, "history.json"))
	if err != nil {
		t.Fatalf("stat history.json: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 on history.json, got %o", info.Mode().Perm())
	}

	s2, err := Open(dir, 50)
	if err != nil {
		t.Fatalf("Open 2: %v", err)
	}
	got := s2.List("")
	if len(got) != 1 || got[0].Text != "persistente" || !got[0].Pinned {
		t.Fatalf("unexpected reloaded items: %+v", got)
	}
}

func TestImageFilePathRejectsTraversal(t *testing.T) {
	s, err := Open(t.TempDir(), 50)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := s.ImageFilePath(Item{ImagePath: "../escape.png"}); err == nil {
		t.Fatalf("expected traversal path to be rejected")
	}
}

func TestSizeLimits(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir, 50)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	bigText := string(bytes.Repeat([]byte("a"), MaxTextBytes+1))
	if _, changed, err := s.AddText(bigText); err != nil || changed {
		t.Fatalf("expected oversized text ignored, got changed=%v err=%v", changed, err)
	}

	bigImg := bytes.Repeat([]byte{0x89}, MaxImageBytes+1)
	if _, changed, err := s.AddImage(bigImg, 100, 100); err != nil || changed {
		t.Fatalf("expected oversized image ignored, got changed=%v err=%v", changed, err)
	}

	if got := s.List(""); len(got) != 0 {
		t.Fatalf("expected empty store, got %d items", len(got))
	}
	entries, err := os.ReadDir(filepath.Join(dir, "images"))
	if err != nil || len(entries) != 0 {
		t.Fatalf("expected no image files written, entries=%d err=%v", len(entries), err)
	}
}

func TestUpdateLimitsTrimsAndCleansImages(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir, 50)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	pinned, _, _ := s.AddText("keep-pinned")
	_, _ = s.TogglePin(pinned.ID)
	time.Sleep(2 * time.Millisecond)
	oldImg, _, _ := s.AddImage([]byte("old-png"), 10, 10)
	time.Sleep(2 * time.Millisecond)
	_, _, _ = s.AddText("newer-1")
	time.Sleep(2 * time.Millisecond)
	_, _, _ = s.AddText("newer-2")

	if err := s.UpdateLimits(1, 1024, 1024, 0); err != nil {
		t.Fatalf("UpdateLimits: %v", err)
	}
	got := s.List("")
	if len(got) != 2 || got[0].ID != pinned.ID || got[1].Text != "newer-2" {
		t.Fatalf("unexpected items after trim: %+v", got)
	}
	oldPath, _ := s.ImageFilePath(oldImg)
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatalf("expected trimmed image removed, err=%v", err)
	}
}

func TestExpireDaysRemovesOldUnpinnedPreservesPinned(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir, 50)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	oldPinned, _, _ := s.AddText("old-pinned")
	_, _ = s.TogglePin(oldPinned.ID)
	oldImg, _, _ := s.AddImage([]byte("expired-png"), 20, 20)
	fresh, _, _ := s.AddText("fresh")

	oldTime := time.Now().UTC().Add(-10 * 24 * time.Hour)
	s.mu.Lock()
	for i := range s.items {
		if s.items[i].ID == oldPinned.ID || s.items[i].ID == oldImg.ID {
			s.items[i].CreatedAt = oldTime
		}
	}
	s.mu.Unlock()

	if err := s.UpdateLimits(50, MaxTextBytes, MaxImageBytes, 7); err != nil {
		t.Fatalf("UpdateLimits: %v", err)
	}
	if _, err := s.PruneExpired(); err != nil {
		t.Fatalf("PruneExpired: %v", err)
	}

	got := s.List("")
	if len(got) != 2 || got[0].ID != oldPinned.ID || got[1].ID != fresh.ID {
		t.Fatalf("unexpected items after expiration: %+v", got)
	}
	oldPath, _ := s.ImageFilePath(oldImg)
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatalf("expected expired image removed, err=%v", err)
	}
}

func TestOpenTightensExistingDirectoryPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "clipgo")
	imagesDir := filepath.Join(dir, "images")
	if err := os.MkdirAll(imagesDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatalf("Chmod dir: %v", err)
	}
	if err := os.Chmod(imagesDir, 0o755); err != nil {
		t.Fatalf("Chmod imagesDir: %v", err)
	}

	if _, err := Open(dir, 50); err != nil {
		t.Fatalf("Open: %v", err)
	}

	for _, p := range []string{dir, imagesDir} {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatalf("Stat %s: %v", p, err)
		}
		if info.Mode().Perm() != 0o700 {
			t.Fatalf("%s perm = %o, want 0700", p, info.Mode().Perm())
		}
	}
}
