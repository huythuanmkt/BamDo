package deck

const SchemaVersion = 1

// Config is the root persisted Stream Deck configuration (deck.json).
type Config struct {
	SchemaVersion   int       `json:"schemaVersion"`
	Version         uint64    `json:"version"` // monotonic revision pushed to connected phones
	ActiveProfileID string    `json:"activeProfileId"`
	Profiles        []Profile `json:"profiles"`
}

// Profile is a complete deck configuration (e.g., General, Coding, Streaming).
// MatchProcess is reserved for automatic profile switching by foreground window.
type Profile struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	MatchProcess string            `json:"matchProcess,omitempty"`
	Grid         GridSpec          `json:"grid"`
	Pages        []Page            `json:"pages"`
	Folders      map[string]Folder `json:"folders,omitempty"`
}

// GridSpec defines rows and columns for a deck page or folder.
type GridSpec struct {
	Cols int `json:"cols"`
	Rows int `json:"rows"`
}

// Page is a swipeable screen inside a profile.
type Page struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Tiles []Tile `json:"tiles"`
}

// Folder is a nested deck grid opened by a folder tile.
type Folder struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Grid  GridSpec `json:"grid"`
	Tiles []Tile   `json:"tiles"`
}

// Tile represents a single button, live widget, toggle key, or touch slider placed on a grid.
type Tile struct {
	ID       string      `json:"id"`
	Col      int         `json:"col"`
	Row      int         `json:"row"`
	ColSpan  int         `json:"colSpan,omitempty"`
	RowSpan  int         `json:"rowSpan,omitempty"`
	Label    string      `json:"label"`
	Sublabel string      `json:"sublabel,omitempty"`
	Color    string      `json:"color,omitempty"`
	Icon     IconSpec    `json:"icon,omitempty"`
	Style    *TileStyle  `json:"style,omitempty"`  // V2.3 Keycap Designer options
	Live     *LiveSpec   `json:"live,omitempty"`   // Live telemetry widget
	Toggle   *ToggleSpec `json:"toggle,omitempty"` // V2.2 Multi-State (A/B) toggle key
	Slider   *SliderSpec `json:"slider,omitempty"` // V2.2 Stream Deck+ touch slider
	Action   ActionSpec  `json:"action"`
}

// TileStyle customizes keycap appearance (V2.3 Keycap Designer).
type TileStyle struct {
	LabelPos       string `json:"labelPos,omitempty"`       // "bottom", "center", "top", "hidden"
	FontSize       string `json:"fontSize,omitempty"`       // "sm", "md", "lg"
	OverlayOpacity int    `json:"overlayOpacity,omitempty"` // 0..100 (0 = auto default)
	GlowColor      string `json:"glowColor,omitempty"`      // "", "blue", "emerald", "amber", "rose", "violet", "cyan"
}

// ToggleSpec configures a 2-state (Off/On) Stream Deck button.
type ToggleSpec struct {
	Enabled    bool        `json:"enabled"`
	LabelOn    string      `json:"labelOn,omitempty"`
	SublabelOn string      `json:"sublabelOn,omitempty"`
	ColorOn    string      `json:"colorOn,omitempty"`
	IconOn     IconSpec    `json:"iconOn,omitempty"`
	ActionOn   *ActionSpec `json:"actionOn,omitempty"`
}

// SliderSpec turns a 2x1 or 1x2 tile into a tactile drag slider.
type SliderSpec struct {
	Kind   string `json:"kind"`             // "master_volume", "app_volume", "brightness", "obs_volume"
	Target string `json:"target,omitempty"` // app process name (e.g. "Spotify.exe") or OBS input name
	Min    int    `json:"min,omitempty"`
	Max    int    `json:"max,omitempty"`
	Step   int    `json:"step,omitempty"`
}

// IconSpec describes how a tile icon is rendered.
type IconSpec struct {
	Type  string `json:"type,omitempty"`  // "builtin", "emoji", "custom", "favicon", "pack", "none"
	Value string `json:"value,omitempty"` // icon key, emoji rune(s), custom icon id, or "packId/file.png"
}

// LiveSpec turns a tile into a real-time telemetry button.
type LiveSpec struct {
	Kind   string `json:"kind"`             // cpu, ram, gpu, disk, network, uptime, weather, mic, media, clock, pomodoro, obs_stream, obs_record, obs_scene, ha_entity, app_audio
	Target string `json:"target,omitempty"` // optional entity_id, OBS scene name, or process name
}

// ActionSpec defines what happens when a tile is pressed.
type ActionSpec struct {
	Kind       string            `json:"kind"` // none, hotkey, macro, text, app, url, script, media, mic, system, webhook, folder, back, page, profile, pomodoro, weather, app_audio, audio_device, soundboard, obs, ha, ai_quick
	Combo      string            `json:"combo,omitempty"`
	Text       string            `json:"text,omitempty"`
	Paste      bool              `json:"paste,omitempty"`
	Target     string            `json:"target,omitempty"`
	Args       string            `json:"args,omitempty"`
	AppName    string            `json:"appName,omitempty"`    // V2.1 per-app audio process name
	WorkingDir string            `json:"workingDir,omitempty"`
	Shell      string            `json:"shell,omitempty"`      // powershell, cmd, python
	Script     string            `json:"script,omitempty"`
	Hidden     bool              `json:"hidden,omitempty"`
	Volume     int               `json:"volume,omitempty"`
	Method     string            `json:"method,omitempty"`
	Body       string            `json:"body,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
	Steps      []MacroStep       `json:"steps,omitempty"`
	Confirm    bool              `json:"confirm,omitempty"`
}

// MacroStep is a single step inside a Multi-Action macro.
type MacroStep struct {
	DelayMs int        `json:"delayMs,omitempty"`
	Action  ActionSpec `json:"action"`
}

// FindTile locates a tile by ID anywhere in the config (across profiles, pages, folders).
func (c *Config) FindTile(profileID, tileID string) (Tile, bool) {
	for _, p := range c.Profiles {
		if profileID != "" && p.ID != profileID {
			continue
		}
		for _, page := range p.Pages {
			for _, t := range page.Tiles {
				if t.ID == tileID {
					return t, true
				}
			}
		}
		for _, folder := range p.Folders {
			for _, t := range folder.Tiles {
				if t.ID == tileID {
					return t, true
				}
			}
		}
	}
	return Tile{}, false
}
