package soundboard

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

const MaxSoundBytes = 5 << 20 // 5 MiB per clip

// Clip describes a persisted Soundboard audio clip.
type Clip struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Ext  string `json:"ext"`
	Size int    `json:"size"`
}

// Store persists user-uploaded .wav/.mp3 soundboard clips and plays them on demand.
type Store struct {
	mu    sync.RWMutex
	dir   string
	clips []Clip
}

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	s := &Store{dir: dir}
	s.loadIndex()
	return s, nil
}

func (s *Store) List() []Clip {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Clip, len(s.clips))
	copy(out, s.clips)
	return out
}

func (s *Store) Save(name string, data []byte, fileName string) (Clip, error) {
	if len(data) == 0 || len(data) > MaxSoundBytes {
		return Clip{}, errors.New("âm thanh phải từ 1 byte đến 5 MiB")
	}
	ext, err := detectAudioExt(data, fileName)
	if err != nil {
		return Clip{}, err
	}
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return Clip{}, err
	}
	id := "snd_" + hex.EncodeToString(raw[:]) + ext
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		cleanName = strings.TrimSuffix(filepath.Base(fileName), filepath.Ext(fileName))
	}
	if cleanName == "" {
		cleanName = id
	}
	if len([]rune(cleanName)) > 40 {
		cleanName = string([]rune(cleanName)[:40])
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.WriteFile(filepath.Join(s.dir, id), data, 0600); err != nil {
		return Clip{}, err
	}
	clip := Clip{ID: id, Name: cleanName, Ext: ext, Size: len(data)}
	s.clips = append(s.clips, clip)
	s.saveIndexLocked()
	return clip, nil
}

func (s *Store) Delete(id string) error {
	if !validID(id) {
		return errors.New("invalid sound id")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = os.Remove(filepath.Join(s.dir, id))
	s.clips = slices.DeleteFunc(s.clips, func(c Clip) bool { return c.ID == id })
	s.saveIndexLocked()
	return nil
}

func (s *Store) Path(id string) (string, error) {
	if !validID(id) {
		return "", errors.New("invalid sound id")
	}
	p := filepath.Join(s.dir, id)
	if _, err := os.Stat(p); err != nil {
		return "", err
	}
	return p, nil
}

func (s *Store) Play(id string, volume int) error {
	if id == "stop_all" {
		StopAll()
		return nil
	}
	p, err := s.Path(id)
	if err != nil {
		return errors.New("không tìm thấy file âm thanh")
	}
	if volume <= 0 || volume > 100 {
		volume = 90
	}
	return playAudioFile(p, volume)
}

func (s *Store) loadIndex() {
	raw, err := os.ReadFile(filepath.Join(s.dir, "index.json"))
	if err != nil {
		return
	}
	var list []Clip
	if json.Unmarshal(raw, &list) == nil {
		for _, c := range list {
			if validID(c.ID) {
				if _, err := os.Stat(filepath.Join(s.dir, c.ID)); err == nil {
					s.clips = append(s.clips, c)
				}
			}
		}
	}
}

func (s *Store) saveIndexLocked() {
	raw, err := json.MarshalIndent(s.clips, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(s.dir, "index.json"), raw, 0600)
}

func validID(id string) bool {
	if len(id) < 8 || len(id) > 64 || strings.Contains(id, "..") || strings.ContainsAny(id, `/\`) {
		return false
	}
	ext := strings.ToLower(filepath.Ext(id))
	return ext == ".wav" || ext == ".mp3"
}

func detectAudioExt(data []byte, fileName string) (string, error) {
	if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WAVE" {
		return ".wav", nil
	}
	if bytes.HasPrefix(data, []byte("ID3")) || (len(data) >= 2 && data[0] == 0xff && (data[1]&0xe0) == 0xe0) {
		return ".mp3", nil
	}
	ext := strings.ToLower(filepath.Ext(fileName))
	if ext == ".mp3" || ext == ".wav" {
		return ext, nil
	}
	return "", errors.New("chỉ hỗ trợ file âm thanh WAV hoặc MP3")
}
