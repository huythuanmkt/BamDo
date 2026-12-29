package icons

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const MaxIconBytes = 2 << 20 // 2 MiB

// Store persists user-uploaded PNG/WebP/SVG icons and fetched website favicons.
type Store struct {
	mu  sync.RWMutex
	dir string
}

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	return &Store{dir: dir}, nil
}

// Save stores a validated image/SVG upload and returns its generated ID (e.g. "ic_a1b2c3.png").
func (s *Store) Save(data []byte, contentType string) (string, error) {
	if len(data) == 0 || len(data) > MaxIconBytes {
		return "", errors.New("icon size must be between 1 byte and 2 MiB")
	}
	ext, err := detectExt(data, contentType)
	if err != nil {
		return "", err
	}
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	id := "ic_" + hex.EncodeToString(raw[:]) + ext
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.WriteFile(filepath.Join(s.dir, id), data, 0600); err != nil {
		return "", err
	}
	return id, nil
}

// Read returns an uploaded icon's raw bytes and safe HTTP content type.
func (s *Store) Read(id string) ([]byte, string, error) {
	if !validID(id) {
		return nil, "", errors.New("invalid icon id")
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, err := os.ReadFile(filepath.Join(s.dir, id))
	if err != nil {
		return nil, "", err
	}
	return data, contentTypeForExt(filepath.Ext(id)), nil
}

// FetchFavicon downloads a website's favicon and caches it locally.
func (s *Store) FetchFavicon(rawURL string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", errors.New("invalid website url")
	}
	target := u.Scheme + "://" + u.Host + "/favicon.ico"
	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Get(target)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", errors.New("favicon unavailable")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxIconBytes+1))
	if err != nil || len(data) == 0 || len(data) > MaxIconBytes {
		return "", errors.New("favicon invalid size")
	}
	return s.Save(data, resp.Header.Get("Content-Type"))
}

func validID(id string) bool {
	if len(id) < 6 || len(id) > 64 || strings.ContainsAny(id, `/\..`) && strings.Contains(id, "..") {
		return false
	}
	if strings.ContainsAny(id, `/\`) {
		return false
	}
	ext := strings.ToLower(filepath.Ext(id))
	return ext == ".png" || ext == ".jpg" || ext == ".webp" || ext == ".ico"
}

func detectExt(data []byte, hinted string) (string, error) {
	switch {
	case bytes.HasPrefix(data, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}):
		return ".png", nil
	case bytes.HasPrefix(data, []byte{0xff, 0xd8, 0xff}):
		return ".jpg", nil
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return ".webp", nil
	case len(data) >= 4 && data[0] == 0 && data[1] == 0 && (data[2] == 1 || data[2] == 2) && data[3] == 0:
		return ".ico", nil
	default:
		if strings.Contains(strings.ToLower(hinted), "image/x-icon") {
			return ".ico", nil
		}
		return "", errors.New("only PNG, JPEG, WebP, or ICO icons are supported")
	}
}

func contentTypeForExt(ext string) string {
	switch strings.ToLower(ext) {
	case ".png":
		return "image/png"
	case ".jpg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".ico":
		return "image/x-icon"
	default:
		return "application/octet-stream"
	}
}
