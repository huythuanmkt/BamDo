package server

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	AccessFull = "full"
	AccessView = "view"
)

func normalizeAccess(a string) string {
	if a == AccessView {
		return AccessView
	}
	return AccessFull
}

// RememberedDevice stores a phone's Ed25519 public key so it can reconnect automatically.
type RememberedDevice struct {
	PubKey            string    `json:"pubKey"`
	Label             string    `json:"label"`
	Access            string    `json:"access"`
	AssignedProfileID string    `json:"assignedProfileId,omitempty"` // V2.3 Multi-Deck independent profile
	Created           time.Time `json:"created"`
	LastSeen          time.Time `json:"lastSeen"`
}

// RememberedStore persists paired phones in %APPDATA%\DeckHop\devices.json.
type RememberedStore struct {
	mu      sync.RWMutex
	path    string
	devices []RememberedDevice
}

func OpenRemembered(path string) (*RememberedStore, error) {
	s := &RememberedStore{path: path}
	if path == "" {
		return s, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return s, nil
		}
		return nil, err
	}
	_ = json.Unmarshal(raw, &s.devices)
	return s, nil
}

func validPubKey(pubKeyB64 string) (ed25519.PublicKey, bool) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(pubKeyB64))
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, false
	}
	return ed25519.PublicKey(raw), true
}

func (s *RememberedStore) Upsert(pubKeyB64, label, access string) (RememberedDevice, error) {
	if _, ok := validPubKey(pubKeyB64); !ok {
		return RememberedDevice{}, errors.New("invalid Ed25519 public key")
	}
	label = sanitizeLabel(label, "Phone")
	access = normalizeAccess(access)
	now := time.Now().UTC()

	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.devices {
		if s.devices[i].PubKey == pubKeyB64 {
			s.devices[i].Label = label
			s.devices[i].Access = access
			s.devices[i].LastSeen = now
			_ = s.writeLocked()
			return s.devices[i], nil
		}
	}
	dev := RememberedDevice{
		PubKey:   pubKeyB64,
		Label:    label,
		Access:   access,
		Created:  now,
		LastSeen: now,
	}
	s.devices = append(s.devices, dev)
	_ = s.writeLocked()
	return dev, nil
}

func (s *RememberedStore) Lookup(pubKeyB64 string) (RememberedDevice, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, d := range s.devices {
		if d.PubKey == pubKeyB64 {
			return d, true
		}
	}
	return RememberedDevice{}, false
}

func (s *RememberedStore) Touch(pubKeyB64 string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.devices {
		if s.devices[i].PubKey == pubKeyB64 {
			s.devices[i].LastSeen = time.Now().UTC()
			_ = s.writeLocked()
			return
		}
	}
}

func (s *RememberedStore) Rename(pubKeyB64, label string) bool {
	label = sanitizeLabel(label, "")
	if label == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.devices {
		if s.devices[i].PubKey == pubKeyB64 {
			s.devices[i].Label = label
			_ = s.writeLocked()
			return true
		}
	}
	return false
}

func (s *RememberedStore) SetAccess(pubKeyB64, access string) bool {
	access = normalizeAccess(access)
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.devices {
		if s.devices[i].PubKey == pubKeyB64 {
			s.devices[i].Access = access
			_ = s.writeLocked()
			return true
		}
	}
	return false
}

func (s *RememberedStore) SetAssignedProfile(pubKeyB64, profileID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.devices {
		if s.devices[i].PubKey == pubKeyB64 {
			s.devices[i].AssignedProfileID = strings.TrimSpace(profileID)
			_ = s.writeLocked()
			return true
		}
	}
	return false
}

func (s *RememberedStore) Remove(pubKeyB64 string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := slices.IndexFunc(s.devices, func(d RememberedDevice) bool { return d.PubKey == pubKeyB64 })
	if idx < 0 {
		return false
	}
	s.devices = slices.Delete(s.devices, idx, idx+1)
	_ = s.writeLocked()
	return true
}

func (s *RememberedStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.devices = nil
	_ = s.writeLocked()
}

func (s *RememberedStore) List() []RememberedDevice {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.devices)
}

func (s *RememberedStore) writeLocked() error {
	if s.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(s.devices, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func sanitizeLabel(label, fallback string) string {
	label = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(label, "\r", " "), "\n", " "))
	runes := []rune(label)
	if len(runes) > 40 {
		runes = runes[:40]
	}
	out := strings.TrimSpace(string(runes))
	if out == "" {
		return fallback
	}
	return out
}
