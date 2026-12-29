package icons

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	MaxPackZipBytes  = 25 << 20 // 25 MiB per .sdIconPack / .zip
	MaxIconsPerPack  = 300
	MaxPackIconBytes = 2 << 20
)

// PackInfo describes an imported .sdIconPack or .zip Stream Deck icon pack.
type PackInfo struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Count int      `json:"count"`
	Icons []string `json:"icons"` // filenames stored inside packs/<id>/
}

func (s *Store) packsDir() string {
	return filepath.Join(s.dir, "packs")
}

// ImportPack extracts PNG/JPG/WebP/ICO icons from an Elgato .sdIconPack or standard .zip archive.
func (s *Store) ImportPack(fileName string, zipBytes []byte) (PackInfo, error) {
	if len(zipBytes) == 0 || len(zipBytes) > MaxPackZipBytes {
		return PackInfo{}, errors.New("file gói icon phải nhỏ hơn 25 MiB")
	}
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return PackInfo{}, errors.New("file không phải định dạng .sdIconPack hoặc .zip hợp lệ")
	}

	packName := strings.TrimSuffix(filepath.Base(fileName), filepath.Ext(fileName))
	packName = strings.TrimSpace(packName)

	// Check Elgato .sdIconPack manifest.json for friendly pack name if present
	for _, f := range zr.File {
		base := strings.ToLower(filepath.Base(f.Name))
		if base == "manifest.json" && f.UncompressedSize64 < 64<<10 {
			if rc, err := f.Open(); err == nil {
				var mf struct {
					Name string `json:"Name"`
				}
				if json.NewDecoder(io.LimitReader(rc, 64<<10)).Decode(&mf) == nil && strings.TrimSpace(mf.Name) != "" {
					packName = strings.TrimSpace(mf.Name)
				}
				_ = rc.Close()
			}
		}
	}
	if packName == "" {
		packName = "Imported Pack"
	}
	if len([]rune(packName)) > 40 {
		packName = string([]rune(packName)[:40])
	}

	var rawID [6]byte
	if _, err := rand.Read(rawID[:]); err != nil {
		return PackInfo{}, err
	}
	packID := "pk_" + hex.EncodeToString(rawID[:])
	destDir := filepath.Join(s.packsDir(), packID)
	if err := os.MkdirAll(destDir, 0700); err != nil {
		return PackInfo{}, err
	}

	seenNames := make(map[string]int)
	var saved []string

	for _, f := range zr.File {
		if f.FileInfo().IsDir() || len(saved) >= MaxIconsPerPack {
			continue
		}
		if strings.Contains(f.Name, "__MACOSX") {
			continue
		}
		lowerBase := strings.ToLower(filepath.Base(f.Name))
		if lowerBase == "icon.png" || strings.HasPrefix(lowerBase, ".") {
			continue
		}
		if f.UncompressedSize64 == 0 || f.UncompressedSize64 > MaxPackIconBytes {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(rc, MaxPackIconBytes+1))
		_ = rc.Close()
		if err != nil || len(data) == 0 || len(data) > MaxPackIconBytes {
			continue
		}
		ext, err := detectExt(data, "")
		if err != nil {
			continue
		}

		stem := sanitizePackFileName(strings.TrimSuffix(filepath.Base(f.Name), filepath.Ext(f.Name)))
		if stem == "" {
			stem = "icon"
		}
		seenNames[stem]++
		finalName := stem + ext
		if seenNames[stem] > 1 {
			finalName = stem + "_" + hex.EncodeToString([]byte{byte(seenNames[stem])}) + ext
		}
		if err := os.WriteFile(filepath.Join(destDir, finalName), data, 0600); err != nil {
			continue
		}
		saved = append(saved, finalName)
	}

	if len(saved) == 0 {
		_ = os.RemoveAll(destDir)
		return PackInfo{}, errors.New("không tìm thấy ảnh PNG/JPG/WebP hợp lệ trong gói")
	}

	slices.Sort(saved)
	info := PackInfo{ID: packID, Name: packName, Count: len(saved), Icons: saved}
	s.mu.Lock()
	rawMeta, _ := json.MarshalIndent(info, "", "  ")
	_ = os.WriteFile(filepath.Join(destDir, "pack.json"), rawMeta, 0600)
	s.mu.Unlock()
	return info, nil
}

// ListPacks returns all imported icon packs sorted by name.
func (s *Store) ListPacks() []PackInfo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entries, err := os.ReadDir(s.packsDir())
	if err != nil {
		return nil
	}
	var packs []PackInfo
	for _, e := range entries {
		if !e.IsDir() || !validPackID(e.Name()) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(s.packsDir(), e.Name(), "pack.json"))
		if err != nil {
			continue
		}
		var p PackInfo
		if json.Unmarshal(raw, &p) == nil && p.ID != "" {
			packs = append(packs, p)
		}
	}
	slices.SortFunc(packs, func(a, b PackInfo) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return packs
}

// DeletePack deletes an imported icon pack by ID.
func (s *Store) DeletePack(packID string) error {
	if !validPackID(packID) {
		return errors.New("invalid pack id")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return os.RemoveAll(filepath.Join(s.packsDir(), packID))
}

// ReadPackIcon reads a single icon image from an imported pack.
func (s *Store) ReadPackIcon(packID, fileName string) ([]byte, string, error) {
	if !validPackID(packID) || !validID(fileName) {
		return nil, "", errors.New("invalid pack icon path")
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, err := os.ReadFile(filepath.Join(s.packsDir(), packID, fileName))
	if err != nil {
		return nil, "", err
	}
	return data, contentTypeForExt(filepath.Ext(fileName)), nil
}

func validPackID(id string) bool {
	return len(id) >= 6 && len(id) <= 48 && strings.HasPrefix(id, "pk_") && !strings.ContainsAny(id, `/\.`)
}

func sanitizePackFileName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else if r == ' ' {
			b.WriteRune('_')
		}
		if b.Len() >= 36 {
			break
		}
	}
	return b.String()
}
