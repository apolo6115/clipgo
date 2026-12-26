package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	DefaultMaxUnpinned = 50
	MaxTextBytes       = 512 * 1024
	MaxImageBytes      = 10 * 1024 * 1024
	KindText           = "text"
	KindImage          = "image"
)

type Kind string

type Item struct {
	ID        string    `json:"id"`
	Kind      Kind      `json:"kind"`
	Hash      string    `json:"hash"`
	Text      string    `json:"text,omitempty"`
	ImagePath string    `json:"image_path,omitempty"`
	Width     int       `json:"width,omitempty"`
	Height    int       `json:"height,omitempty"`
	Pinned    bool      `json:"pinned"`
	CreatedAt time.Time `json:"created_at"`
}

// Store persists clipboard history and PNG assets in a private user directory.
type Store struct {
	mu            sync.RWMutex
	dir           string
	maxUnpinned   int
	maxTextBytes  int
	maxImageBytes int
	expireDays    int
	items         []Item
}

func DefaultDir() (string, error) {
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return filepath.Join(xdg, "clipgo"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".local", "share", "clipgo"), nil
}

// Open initializes the store directory and loads existing history if present.
func Open(dir string, maxUnpinned int) (*Store, error) {
	if maxUnpinned <= 0 {
		maxUnpinned = DefaultMaxUnpinned
	}
	imagesDir := filepath.Join(dir, "images")
	if err := os.MkdirAll(imagesDir, 0o700); err != nil {
		return nil, fmt.Errorf("create store directory: %w", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return nil, fmt.Errorf("chmod store directory: %w", err)
	}
	if err := os.Chmod(imagesDir, 0o700); err != nil {
		return nil, fmt.Errorf("chmod images directory: %w", err)
	}

	s := &Store{
		dir:           dir,
		maxUnpinned:   maxUnpinned,
		maxTextBytes:  MaxTextBytes,
		maxImageBytes: MaxImageBytes,
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) historyPath() string {
	return filepath.Join(s.dir, "history.json")
}

func (s *Store) imagesDir() string {
	return filepath.Join(s.dir, "images")
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.historyPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read history: %w", err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return nil
	}

	var items []Item
	if err := json.Unmarshal(data, &items); err != nil {
		return fmt.Errorf("decode history: %w", err)
	}
	s.items = items
	return nil
}

func (s *Store) UpdateLimits(maxUnpinned, maxTextBytes, maxImageBytes, expireDays int) error {
	if maxUnpinned <= 0 {
		maxUnpinned = DefaultMaxUnpinned
	}
	if maxTextBytes <= 0 {
		maxTextBytes = MaxTextBytes
	}
	if maxImageBytes <= 0 {
		maxImageBytes = MaxImageBytes
	}
	if expireDays < 0 {
		expireDays = 0
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.maxUnpinned = maxUnpinned
	s.maxTextBytes = maxTextBytes
	s.maxImageBytes = maxImageBytes
	s.expireDays = expireDays

	evicted := append(s.purgeExpiredLocked(time.Now().UTC()), s.trimUnpinnedLocked()...)
	if len(evicted) == 0 {
		return nil
	}
	if err := s.saveLocked(); err != nil {
		return err
	}
	s.removeOrphanImagesLocked(evicted)
	return nil
}

func (s *Store) PruneExpired() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	evicted := s.purgeExpiredLocked(time.Now().UTC())
	if len(evicted) == 0 {
		return false, nil
	}
	if err := s.saveLocked(); err != nil {
		return false, err
	}
	s.removeOrphanImagesLocked(evicted)
	return true, nil
}

func (s *Store) AddText(text string) (Item, bool, error) {
	if strings.TrimSpace(text) == "" {
		return Item{}, false, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if len(text) > s.maxTextBytes {
		return Item{}, false, nil
	}

	sum := sha256.Sum256([]byte(text))
	hash := hex.EncodeToString(sum[:])

	item := Item{
		ID:        string(KindText) + "-" + hash[:16],
		Kind:      KindText,
		Hash:      hash,
		Text:      text,
		CreatedAt: time.Now().UTC(),
	}
	return s.upsertLocked(item)
}

func (s *Store) AddImage(pngData []byte, width, height int) (Item, bool, error) {
	if len(pngData) == 0 {
		return Item{}, false, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if len(pngData) > s.maxImageBytes {
		return Item{}, false, nil
	}

	sum := sha256.Sum256(pngData)
	hash := hex.EncodeToString(sum[:])
	relName := hash + ".png"

	imgPath := filepath.Join(s.imagesDir(), relName)
	if _, err := os.Stat(imgPath); errors.Is(err, os.ErrNotExist) {
		if err := atomicWriteFile(imgPath, pngData); err != nil {
			return Item{}, false, fmt.Errorf("write image asset: %w", err)
		}
	}

	item := Item{
		ID:        string(KindImage) + "-" + hash[:16],
		Kind:      KindImage,
		Hash:      hash,
		ImagePath: relName,
		Width:     width,
		Height:    height,
		CreatedAt: time.Now().UTC(),
	}
	return s.upsertLocked(item)
}

func (s *Store) upsertLocked(incoming Item) (Item, bool, error) {
	for i, existing := range s.items {
		if existing.Kind == incoming.Kind && existing.Hash == incoming.Hash {
			incoming.Pinned = existing.Pinned
			s.items = append(s.items[:i], s.items[i+1:]...)
			s.items = append([]Item{incoming}, s.items...)
			if err := s.saveLocked(); err != nil {
				return Item{}, false, err
			}
			return incoming, true, nil
		}
	}

	s.items = append([]Item{incoming}, s.items...)
	evicted := append(s.purgeExpiredLocked(time.Now().UTC()), s.trimUnpinnedLocked()...)
	if err := s.saveLocked(); err != nil {
		return Item{}, false, err
	}
	s.removeOrphanImagesLocked(evicted)
	return incoming, true, nil
}

func (s *Store) purgeExpiredLocked(now time.Time) []Item {
	if s.expireDays <= 0 {
		return nil
	}
	cutoff := now.Add(-time.Duration(s.expireDays) * 24 * time.Hour)
	var kept, evicted []Item
	for _, it := range s.items {
		if !it.Pinned && it.CreatedAt.Before(cutoff) {
			evicted = append(evicted, it)
			continue
		}
		kept = append(kept, it)
	}
	if len(evicted) > 0 {
		s.items = kept
	}
	return evicted
}

func (s *Store) trimUnpinnedLocked() []Item {
	var unpinned []Item
	for _, it := range s.items {
		if !it.Pinned {
			unpinned = append(unpinned, it)
		}
	}
	if len(unpinned) <= s.maxUnpinned {
		return nil
	}

	sort.SliceStable(unpinned, func(i, j int) bool {
		return unpinned[i].CreatedAt.After(unpinned[j].CreatedAt)
	})
	evicted := unpinned[s.maxUnpinned:]
	drop := make(map[string]bool, len(evicted))
	for _, it := range evicted {
		drop[it.ID] = true
	}

	kept := make([]Item, 0, len(s.items)-len(evicted))
	for _, it := range s.items {
		if !drop[it.ID] {
			kept = append(kept, it)
		}
	}
	s.items = kept
	return evicted
}

func (s *Store) TogglePin(id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.items {
		if s.items[i].ID == id {
			s.items[i].Pinned = !s.items[i].Pinned
			pinned := s.items[i].Pinned
			if err := s.saveLocked(); err != nil {
				return false, err
			}
			return pinned, nil
		}
	}
	return false, fmt.Errorf("item %q not found", id)
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, it := range s.items {
		if it.ID == id {
			s.items = append(s.items[:i], s.items[i+1:]...)
			if err := s.saveLocked(); err != nil {
				return err
			}
			s.removeOrphanImagesLocked([]Item{it})
			return nil
		}
	}
	return nil
}

func (s *Store) ClearUnpinned() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	kept := make([]Item, 0, len(s.items))
	for _, it := range s.items {
		if it.Pinned {
			kept = append(kept, it)
		}
	}
	s.items = kept
	if err := s.saveLocked(); err != nil {
		return err
	}

	// Scan images dir so any stale unreferenced PNG is removed too.
	referenced := make(map[string]bool, len(s.items))
	for _, it := range s.items {
		if it.ImagePath != "" {
			referenced[it.ImagePath] = true
		}
	}
	entries, err := os.ReadDir(s.imagesDir())
	if err != nil {
		return nil
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !referenced[entry.Name()] {
			_ = os.Remove(filepath.Join(s.imagesDir(), entry.Name()))
		}
	}
	return nil
}

func (s *Store) List(query string) []Item {
	s.mu.RLock()
	defer s.mu.RUnlock()

	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]Item, 0, len(s.items))
	for _, it := range s.items {
		if q == "" || matchesQuery(it, q) {
			out = append(out, it)
		}
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Pinned != out[j].Pinned {
			return out[i].Pinned
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}

func matchesQuery(it Item, lowerQuery string) bool {
	if it.Kind == KindText {
		return strings.Contains(strings.ToLower(it.Text), lowerQuery)
	}
	if it.Kind == KindImage {
		if strings.Contains("imagen", lowerQuery) || strings.Contains("image", lowerQuery) {
			return true
		}
		dims := fmt.Sprintf("%dx%d", it.Width, it.Height)
		return strings.Contains(dims, lowerQuery)
	}
	return false
}

func (s *Store) ImageFilePath(item Item) (string, error) {
	if item.ImagePath == "" || item.ImagePath == "." || item.ImagePath == ".." || filepath.Base(item.ImagePath) != item.ImagePath {
		return "", fmt.Errorf("invalid image path %q", item.ImagePath)
	}
	return filepath.Join(s.imagesDir(), item.ImagePath), nil
}

func (s *Store) ImageBytes(item Item) ([]byte, error) {
	p, err := s.ImageFilePath(item)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(p)
}

func (s *Store) removeOrphanImagesLocked(removed []Item) {
	if len(removed) == 0 {
		return
	}
	referenced := make(map[string]bool, len(s.items))
	for _, it := range s.items {
		if it.ImagePath != "" {
			referenced[it.ImagePath] = true
		}
	}
	for _, it := range removed {
		if it.ImagePath != "" && !referenced[it.ImagePath] {
			if p, err := s.ImageFilePath(it); err == nil {
				_ = os.Remove(p)
			}
		}
	}
}

func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(s.items, "", "  ")
	if err != nil {
		return fmt.Errorf("encode history: %w", err)
	}
	return atomicWriteFile(s.historyPath(), data)
}

func atomicWriteFile(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".clipgo-*.tmp")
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
