package deck

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"sync"
	"time"
)

const maxBackups = 14

// Store manages the active Stream Deck configuration with atomic persistence,
// rolling backups, and live change notifications.
type Store struct {
	mu          sync.RWMutex
	path        string
	backupDir   string
	cfg         Config
	subscribers []func(Config)
}

func Open(path string) (*Store, error) {
	s := &Store{
		path:      path,
		backupDir: filepath.Join(filepath.Dir(path), "backups"),
		cfg:       DefaultConfig(),
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			_ = s.writeLocked()
			return s, nil
		}
		return nil, err
	}
	var loaded Config
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return nil, err
	}
	if err := Validate(&loaded); err != nil {
		return nil, err
	}
	if loaded.Version == 0 {
		loaded.Version = 1
	}
	// Automatically upgrade unmodified initial v1 preset to the clean Page 2+ Controls preset
	// (since Page 1 is now the fixed StatHop-style Board). Never touches user-edited decks (Version > 1).
	if loaded.Version == 1 && len(loaded.Profiles) > 0 && loaded.Profiles[0].ID == "general" &&
		len(loaded.Profiles[0].Pages) > 0 && (loaded.Profiles[0].Pages[0].ID == "main" || loaded.Profiles[0].Pages[0].ID == "overview") {
		s.cfg = DefaultConfig()
		_ = s.writeLocked()
		return s, nil
	}
	s.cfg = loaded
	return s, nil
}

func (s *Store) Get() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneConfig(s.cfg)
}

func (s *Store) Subscribe(fn func(Config)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subscribers = append(s.subscribers, fn)
}

func (s *Store) Save(next Config) (Config, error) {
	if err := Validate(&next); err != nil {
		return Config{}, err
	}
	s.mu.Lock()
	next.Version = s.cfg.Version + 1
	prev := s.cfg
	s.cfg = cloneConfig(next)
	if err := s.writeLocked(); err != nil {
		s.cfg = prev
		s.mu.Unlock()
		return Config{}, err
	}
	s.backupDailyLocked()
	out := cloneConfig(s.cfg)
	subs := slices.Clone(s.subscribers)
	s.mu.Unlock()

	for _, fn := range subs {
		fn(out)
	}
	return out, nil
}

func (s *Store) SetActiveProfile(profileID string) (Config, error) {
	s.mu.Lock()
	found := false
	for _, p := range s.cfg.Profiles {
		if p.ID == profileID {
			found = true
			break
		}
	}
	if !found {
		s.mu.Unlock()
		return Config{}, errors.New("profile not found")
	}
	if s.cfg.ActiveProfileID == profileID {
		out := cloneConfig(s.cfg)
		s.mu.Unlock()
		return out, nil
	}
	s.cfg.ActiveProfileID = profileID
	s.cfg.Version++
	if err := s.writeLocked(); err != nil {
		s.mu.Unlock()
		return Config{}, err
	}
	out := cloneConfig(s.cfg)
	subs := slices.Clone(s.subscribers)
	s.mu.Unlock()
	for _, fn := range subs {
		fn(out)
	}
	return out, nil
}

func (s *Store) ExportJSON() ([]byte, error) {
	cfg := s.Get()
	return json.MarshalIndent(cfg, "", "  ")
}

func (s *Store) ImportJSON(data []byte) (Config, error) {
	if len(data) > 2<<20 {
		return Config{}, errors.New("deck JSON exceeds 2 MiB limit")
	}
	var incoming Config
	if err := json.Unmarshal(data, &incoming); err != nil {
		return Config{}, err
	}
	return s.Save(incoming)
}

func (s *Store) ResetDefault() (Config, error) {
	return s.Save(DefaultConfig())
}

func (s *Store) writeLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(s.cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0600); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func (s *Store) backupDailyLocked() {
	if err := os.MkdirAll(s.backupDir, 0700); err != nil {
		return
	}
	name := "deck-" + time.Now().Format("2006-01-02") + ".json"
	target := filepath.Join(s.backupDir, name)
	if _, err := os.Stat(target); err == nil {
		return
	}
	raw, err := json.MarshalIndent(s.cfg, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(target, raw, 0600)
	entries, err := os.ReadDir(s.backupDir)
	if err != nil || len(entries) <= maxBackups {
		return
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".json" {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for len(names) > maxBackups {
		_ = os.Remove(filepath.Join(s.backupDir, names[0]))
		names = names[1:]
	}
}

func cloneConfig(in Config) Config {
	raw, _ := json.Marshal(in)
	var out Config
	_ = json.Unmarshal(raw, &out)
	return out
}
