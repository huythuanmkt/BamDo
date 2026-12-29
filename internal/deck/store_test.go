package deck

import (
	"path/filepath"
	"testing"
)

func TestDefaultConfigValid(t *testing.T) {
	cfg := DefaultConfig()
	if err := Validate(&cfg); err != nil {
		t.Fatalf("default config invalid: %v", err)
	}
	if len(cfg.Profiles) < 3 {
		t.Fatalf("expected 3 default profiles, got %d", len(cfg.Profiles))
	}
	if _, ok := cfg.FindTile("general", "c2-mic"); !ok {
		t.Fatal("expected mic control tile on controls page")
	}
	if _, ok := cfg.FindTile("general", "c2-play"); !ok {
		t.Fatal("expected media control tile on controls page")
	}
	if _, ok := cfg.FindTile("general", "sf-lock"); !ok {
		t.Fatal("expected lock tile inside sys-folder")
	}
}

func TestValidateRejectsOverlapAndInvalidActions(t *testing.T) {
	cfg := DefaultConfig()
	// Create overlap at (0,0)
	cfg.Profiles[0].Pages[0].Tiles = append(cfg.Profiles[0].Pages[0].Tiles, Tile{
		ID: "dup-pos", Col: 0, Row: 0, ColSpan: 1, RowSpan: 1,
		Label: "Overlap", Action: ActionSpec{Kind: "none"},
	})
	if err := Validate(&cfg); err == nil {
		t.Fatal("expected overlap error")
	}

	// Reject nested macro
	cfg2 := DefaultConfig()
	cfg2.Profiles[0].Pages[0].Tiles[0].Action = ActionSpec{
		Kind: "macro",
		Steps: []MacroStep{
			{Action: ActionSpec{Kind: "macro", Steps: []MacroStep{{Action: ActionSpec{Kind: "none"}}}}},
		},
	}
	if err := Validate(&cfg2); err == nil {
		t.Fatal("expected nested macro rejection")
	}

	// Reject javascript: URL
	cfg3 := DefaultConfig()
	cfg3.Profiles[0].Pages[0].Tiles[0].Action = ActionSpec{
		Kind: "url", Target: "javascript:alert(1)",
	}
	if err := Validate(&cfg3); err == nil {
		t.Fatal("expected invalid url scheme rejection")
	}
}

func TestStoreSaveExportImportAndSubscribe(t *testing.T) {
	path := filepath.Join(t.TempDir(), "deck.json")
	store, err := Open(path)
	if err != nil {
		t.Fatalf("open failed: %v", err)
	}
	notified := 0
	store.Subscribe(func(c Config) { notified = int(c.Version) })

	cfg, err := store.SetActiveProfile("coding")
	if err != nil {
		t.Fatalf("set profile failed: %v", err)
	}
	if cfg.ActiveProfileID != "coding" || notified != int(cfg.Version) {
		t.Fatalf("unexpected active profile or notify state: %s / %d", cfg.ActiveProfileID, notified)
	}

	exported, err := store.ExportJSON()
	if err != nil {
		t.Fatalf("export failed: %v", err)
	}
	imported, err := store.ImportJSON(exported)
	if err != nil {
		t.Fatalf("import failed: %v", err)
	}
	if imported.Version <= cfg.Version {
		t.Fatalf("expected version bump on import")
	}

	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("reopen failed: %v", err)
	}
	if reopened.Get().ActiveProfileID != "coding" {
		t.Fatalf("persisted active profile mismatch")
	}
}

func TestValidateVer2Features(t *testing.T) {
	cfg := Config{
		SchemaVersion:   SchemaVersion,
		ActiveProfileID: "v2",
		Profiles: []Profile{{
			ID: "v2", Name: "V2 Suite", MatchProcess: "obs64.exe, Code.exe",
			Grid: GridSpec{Cols: 5, Rows: 3},
			Pages: []Page{{
				ID: "p1", Name: "Main",
				Tiles: []Tile{
					{
						ID: "t-obs", Col: 0, Row: 0, Label: "OBS Live",
						Live:   &LiveSpec{Kind: "obs_stream"},
						Style:  &TileStyle{LabelPos: "bottom", FontSize: "lg", OverlayOpacity: 60, GlowColor: "rose"},
						Action: ActionSpec{Kind: "obs", Target: "toggle_stream"},
					},
					{
						ID: "t-slider", Col: 1, Row: 0, ColSpan: 2, RowSpan: 1, Label: "Spotify Vol",
						Slider: &SliderSpec{Kind: "app_volume", Target: "Spotify.exe"},
						Action: ActionSpec{Kind: "none"},
					},
					{
						ID: "t-ha", Col: 3, Row: 0, Label: "Desk Lamp",
						Live:   &LiveSpec{Kind: "ha_entity", Target: "light.desk"},
						Toggle: &ToggleSpec{Enabled: true, LabelOn: "Lamp ON", ColorOn: "amber"},
						Action: ActionSpec{Kind: "ha", Target: "light.desk", Args: "toggle"},
					},
					{
						ID: "t-ai", Col: 4, Row: 0, Label: "AI Translate",
						Action: ActionSpec{Kind: "ai_quick", Text: "Translate to English"},
					},
					{
						ID: "t-snd", Col: 0, Row: 1, Label: "Airhorn",
						Action: ActionSpec{Kind: "soundboard", Target: "snd_12345678.mp3", Volume: 85},
					},
					{
						ID: "t-dev", Col: 1, Row: 1, Label: "Audio Out",
						Action: ActionSpec{Kind: "audio_device", Target: "cycle"},
					},
					{
						ID: "t-appvol", Col: 2, Row: 1, Label: "Discord",
						Live:   &LiveSpec{Kind: "app_audio", Target: "Discord.exe"},
						Action: ActionSpec{Kind: "app_audio", AppName: "Discord.exe", Target: "mute"},
					},
					{
						ID: "t-min", Col: 3, Row: 1, Label: "Minimize",
						Action: ActionSpec{Kind: "minimize_app"},
					},
					{
						ID: "t-max", Col: 4, Row: 1, Label: "Maximize",
						Action: ActionSpec{Kind: "maximize_app", AppName: "chrome.exe", Target: "toggle"},
					},
					{
						ID: "t-close", Col: 0, Row: 2, Label: "Close App",
						Action: ActionSpec{Kind: "close_app"},
					},
					{
						ID: "t-sw", Col: 1, Row: 2, Label: "Switch App",
						Action: ActionSpec{Kind: "switch_app", Target: "focus", AppName: "chrome.exe"},
					},
					{
						ID: "t-snap", Col: 2, Row: 2, Label: "Snap Left",
						Action: ActionSpec{Kind: "snap_window", Target: "left"},
					},
					{
						ID: "t-pin", Col: 3, Row: 2, Label: "Pin Top",
						Action: ActionSpec{Kind: "pin_window"},
					},
					{
						ID: "t-tab", Col: 4, Row: 2, Label: "Next Tab",
						Action: ActionSpec{Kind: "switch_tab", Target: "next"},
					},
				},
			}},
		}},
	}
	if err := Validate(&cfg); err != nil {
		t.Fatalf("expected valid V2 config, got error: %v", err)
	}
}
