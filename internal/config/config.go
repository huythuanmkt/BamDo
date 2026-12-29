package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	DefaultPort uint16 = 47880
	AppVersion         = "2.0.0"
)

// BoardWidgets configures which cards are shown on Fixed Page 1 (StatHop Overview).
type BoardWidgets struct {
	Clock    bool `json:"clock"`
	Weather  bool `json:"weather"`
	Pomodoro bool `json:"pomodoro"`
	Computer bool `json:"computer"`
	Media    bool `json:"media"`
	Status   bool `json:"status"` // V2 quick status strip (Active App, OBS, Output Device)
}

func DefaultBoardWidgets() BoardWidgets {
	return BoardWidgets{
		Clock:    true,
		Weather:  true,
		Pomodoro: true,
		Computer: true,
		Media:    true,
		Status:   true,
	}
}

// Settings holds desktop application preferences persisted in %APPDATA%\DeckHop\config.json.
type Settings struct {
	Language          string       `json:"language"`                    // "vi" or "en"
	PreferredNetwork  string       `json:"preferredNetwork"`            // interface name
	Port              uint16       `json:"port"`                        // listening port (default 47880)
	StartWithWindows  bool         `json:"startWithWindows"`            // auto-start in background
	CloseToTray       bool         `json:"closeToTray"`                 // hide to tray instead of quitting
	PomodoroWorkMin   int          `json:"pomodoroWorkMin"`             // default 25
	PomodoroBreakMin  int          `json:"pomodoroBreakMin"`            // default 5
	ConfirmDangerous  bool         `json:"confirmDangerous"`            // require tap confirmation for shutdown/dangerous scripts
	KeepPhoneAwake    bool         `json:"keepPhoneAwake"`              // request Wake Lock on phone/tablet
	HapticFeedback    bool         `json:"hapticFeedback"`              // vibrate on tile press when supported
	WeatherCity       string       `json:"weatherCity"`                 // display city name (e.g. "Hà Nội")
	WeatherLat        float64      `json:"weatherLat"`                  // latitude
	WeatherLon        float64      `json:"weatherLon"`                  // longitude
	WeatherUnit       string       `json:"weatherUnit"`                 // "C" or "F"
	AutoSwitchProfile bool         `json:"autoSwitchProfile"`           // V2.1 auto-switch profile by foreground window
	AutoReturnProfile bool         `json:"autoReturnProfile"`           // V2.4 auto-return to default profile when leaving matched app
	OBSEnabled        bool         `json:"obsEnabled"`                  // V2.2 connect OBS Studio WebSocket v5
	OBSURL            string       `json:"obsUrl"`                      // default "ws://127.0.0.1:4455"
	OBSPassword       string       `json:"obsPassword,omitempty"`       // OBS WebSocket v5 password
	HAEnabled         bool         `json:"haEnabled"`                   // V2.2 Home Assistant integration
	HAURL             string       `json:"haUrl,omitempty"`             // e.g. "http://homeassistant.local:8123"
	HAToken           string       `json:"haToken,omitempty"`           // Long-Lived Access Token
	AIProvider        string       `json:"aiProvider,omitempty"`        // "gemini" or "openai"
	AIBaseURL         string       `json:"aiBaseUrl,omitempty"`         // optional custom OpenAI-compatible base URL
	AIModel           string       `json:"aiModel,omitempty"`           // e.g. "gemini-2.5-flash" or "gpt-4o-mini"
	AIKey             string       `json:"aiKey,omitempty"`             // API key for AI Quick Action
	BoardWidgets      BoardWidgets `json:"boardWidgets"`                // V2.3 Page 1 widget visibility
	UpdateRepo        string       `json:"updateRepo,omitempty"`        // GitHub "owner/repo" for release checks
}

func Default() Settings {
	return Settings{
		Language:          "vi",
		Port:              DefaultPort,
		CloseToTray:       true,
		PomodoroWorkMin:   25,
		PomodoroBreakMin:  5,
		ConfirmDangerous:  true,
		KeepPhoneAwake:    true,
		HapticFeedback:    true,
		WeatherCity:       "Hà Nội",
		WeatherLat:        21.0285,
		WeatherLon:        105.8542,
		WeatherUnit:       "C",
		AutoSwitchProfile: false,
		AutoReturnProfile: false,
		OBSURL:            "ws://127.0.0.1:4455",
		AIProvider:        "gemini",
		AIModel:           "gemini-2.5-flash",
		BoardWidgets:      DefaultBoardWidgets(),
		UpdateRepo:        "huythuanmkt/BamDo",
	}
}

func (s *Settings) Normalize() {
	if s.Language != "en" && s.Language != "vi" {
		s.Language = "vi"
	}
	if s.Port == 0 || s.Port < 1024 {
		s.Port = DefaultPort
	}
	if s.PomodoroWorkMin < 1 || s.PomodoroWorkMin > 180 {
		s.PomodoroWorkMin = 25
	}
	if s.PomodoroBreakMin < 1 || s.PomodoroBreakMin > 60 {
		s.PomodoroBreakMin = 5
	}
	s.WeatherCity = strings.TrimSpace(s.WeatherCity)
	if s.WeatherCity == "" && s.WeatherLat == 0 && s.WeatherLon == 0 {
		s.WeatherCity = "Hà Nội"
		s.WeatherLat = 21.0285
		s.WeatherLon = 105.8542
	}
	if s.WeatherLat < -90 || s.WeatherLat > 90 || s.WeatherLon < -180 || s.WeatherLon > 180 {
		s.WeatherLat = 21.0285
		s.WeatherLon = 105.8542
	}
	if s.WeatherUnit != "F" {
		s.WeatherUnit = "C"
	}
	s.OBSURL = strings.TrimSpace(s.OBSURL)
	if s.OBSURL == "" {
		s.OBSURL = "ws://127.0.0.1:4455"
	}
	s.HAURL = strings.TrimRight(strings.TrimSpace(s.HAURL), "/")
	s.AIBaseURL = strings.TrimRight(strings.TrimSpace(s.AIBaseURL), "/")
	if s.AIProvider != "openai" && s.AIProvider != "gemini" {
		s.AIProvider = "gemini"
	}
	s.AIModel = strings.TrimSpace(s.AIModel)
	if s.AIModel == "" {
		if s.AIProvider == "openai" {
			s.AIModel = "gpt-4o-mini"
		} else {
			s.AIModel = "gemini-2.5-flash"
		}
	}
	// If loading an older v1 config where all BoardWidgets are zero-values, default them all ON.
	w := s.BoardWidgets
	if !w.Clock && !w.Weather && !w.Pomodoro && !w.Computer && !w.Media && !w.Status {
		s.BoardWidgets = DefaultBoardWidgets()
	}
}

// DataDir returns %APPDATA%\DeckHop (or platform config dir / DeckHop).
func DataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "DeckHop")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return dir, nil
}

type Store struct {
	mu       sync.RWMutex
	path     string
	settings Settings
}

func Open(path string) (*Store, error) {
	s := &Store{
		path:     path,
		settings: Default(),
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return s, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, &s.settings); err != nil {
		return nil, err
	}
	s.settings.Normalize()
	return s, nil
}

func (s *Store) Get() Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings
}

func (s *Store) Save(next Settings) error {
	next.Normalize()
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(next, "", "  ")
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
	s.settings = next
	return nil
}
