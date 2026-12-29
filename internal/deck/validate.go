package deck

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
)

const (
	MaxProfiles   = 20
	MaxPages      = 12
	MaxFolders    = 40
	MaxTiles      = 48
	MaxMacroSteps = 20
	MaxDelayMs    = 30000
	MaxTextLen    = 4000
	MaxScriptLen  = 8000
)

var validColors = []string{
	"", "slate", "blue", "indigo", "violet", "emerald", "teal", "amber", "rose", "crimson", "obsidian",
}

var validLiveKinds = []string{
	"cpu", "ram", "gpu", "disk", "network", "uptime", "weather", "mic", "media", "clock", "pomodoro",
	"obs_stream", "obs_record", "obs_scene", "ha_entity", "app_audio",
}

var validActionKinds = []string{
	"", "none", "hotkey", "macro", "text", "app", "url", "script",
	"media", "mic", "system", "webhook", "folder", "back", "page", "profile", "pomodoro", "weather",
	"app_audio", "audio_device", "soundboard", "obs", "ha", "ai_quick",
	"minimize_app", "maximize_app", "close_app",
	"switch_app", "snap_window", "pin_window", "switch_tab", "virtual_desktop",
}

var validSliderKinds = []string{
	"master_volume", "app_volume", "brightness", "obs_volume",
}

var validOBSTargets = []string{
	"switch_scene", "toggle_stream", "toggle_record", "pause_record", "save_replay", "toggle_mute", "toggle_source",
}

var validAppAudioTargets = []string{
	"volume_up", "volume_down", "mute", "set_volume",
}

var validLabelPos = []string{"", "bottom", "center", "top", "hidden"}
var validFontSizes = []string{"", "sm", "md", "lg"}
var validGlowColors = []string{"", "blue", "emerald", "amber", "rose", "violet", "cyan"}

var validMediaTargets = []string{
	"play_pause", "next", "previous", "volume_up", "volume_down", "mute", "set_volume",
}

var validMicTargets = []string{
	"", "toggle", "mute", "unmute",
}

var validSystemTargets = []string{
	"lock", "desktop", "screenshot", "sleep", "shutdown",
}

var validSwitchAppTargets = []string{
	"", "last", "focus",
}

var validSnapTargets = []string{
	"", "left", "right", "monitor_left", "monitor_right",
}

var validSwitchTabTargets = []string{
	"", "next", "prev", "new", "close", "reopen",
}

var validVirtualDesktopTargets = []string{
	"", "left", "right", "overview", "new", "close",
}

var validPomodoroTargets = []string{
	"", "toggle", "reset", "skip",
}

var validShells = []string{
	"", "powershell", "cmd", "python",
}

// Validate checks and normalizes a Config before persisting or importing.
func Validate(cfg *Config) error {
	if cfg == nil {
		return errors.New("deck config is nil")
	}
	if cfg.SchemaVersion == 0 {
		cfg.SchemaVersion = SchemaVersion
	}
	if cfg.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported deck schema version %d", cfg.SchemaVersion)
	}
	if len(cfg.Profiles) == 0 {
		return errors.New("deck must contain at least one profile")
	}
	if len(cfg.Profiles) > MaxProfiles {
		return fmt.Errorf("too many profiles (max %d)", MaxProfiles)
	}

	profileIDs := make(map[string]bool, len(cfg.Profiles))
	for i := range cfg.Profiles {
		p := &cfg.Profiles[i]
		p.ID = strings.TrimSpace(p.ID)
		p.Name = strings.TrimSpace(p.Name)
		if p.ID == "" || len(p.ID) > 64 {
			return fmt.Errorf("profile %d has invalid id", i)
		}
		if profileIDs[p.ID] {
			return fmt.Errorf("duplicate profile id %q", p.ID)
		}
		profileIDs[p.ID] = true
		if p.Name == "" || len([]rune(p.Name)) > 60 {
			return fmt.Errorf("profile %q has invalid name", p.ID)
		}
		normalizeGrid(&p.Grid)
		if len(p.Pages) == 0 {
			return fmt.Errorf("profile %q must have at least one page", p.ID)
		}
		if len(p.Pages) > MaxPages {
			return fmt.Errorf("profile %q has too many pages (max %d)", p.ID, MaxPages)
		}
		pageIDs := make(map[string]bool, len(p.Pages))
		for j := range p.Pages {
			pg := &p.Pages[j]
			pg.ID = strings.TrimSpace(pg.ID)
			pg.Name = strings.TrimSpace(pg.Name)
			if pg.ID == "" || pageIDs[pg.ID] {
				return fmt.Errorf("profile %q has invalid or duplicate page id %q", p.ID, pg.ID)
			}
			pageIDs[pg.ID] = true
			if pg.Name == "" {
				pg.Name = fmt.Sprintf("Page %d", j+1)
			}
			if err := validateTiles(pg.Tiles, p.Grid); err != nil {
				return fmt.Errorf("profile %q page %q: %w", p.ID, pg.ID, err)
			}
		}
		if len(p.Folders) > MaxFolders {
			return fmt.Errorf("profile %q has too many folders (max %d)", p.ID, MaxFolders)
		}
		for fid, folder := range p.Folders {
			if fid == "" || len(fid) > 64 {
				return fmt.Errorf("profile %q has invalid folder id", p.ID)
			}
			folder.ID = fid
			folder.Name = strings.TrimSpace(folder.Name)
			if folder.Name == "" {
				folder.Name = "Folder"
			}
			if folder.Grid.Cols == 0 && folder.Grid.Rows == 0 {
				folder.Grid = p.Grid
			}
			normalizeGrid(&folder.Grid)
			if err := validateTiles(folder.Tiles, folder.Grid); err != nil {
				return fmt.Errorf("profile %q folder %q: %w", p.ID, fid, err)
			}
			p.Folders[fid] = folder
		}
	}

	if !profileIDs[cfg.ActiveProfileID] {
		cfg.ActiveProfileID = cfg.Profiles[0].ID
	}
	return nil
}

func normalizeGrid(g *GridSpec) {
	if g.Cols < 2 {
		g.Cols = 5
	}
	if g.Cols > 8 {
		g.Cols = 8
	}
	if g.Rows < 2 {
		g.Rows = 3
	}
	if g.Rows > 6 {
		g.Rows = 6
	}
}

func validateTiles(tiles []Tile, grid GridSpec) error {
	if len(tiles) > MaxTiles {
		return fmt.Errorf("too many tiles (max %d)", MaxTiles)
	}
	occupied := make([][]bool, grid.Rows)
	for r := range occupied {
		occupied[r] = make([]bool, grid.Cols)
	}
	seenIDs := make(map[string]bool, len(tiles))
	for i := range tiles {
		t := &tiles[i]
		t.ID = strings.TrimSpace(t.ID)
		if t.ID == "" || len(t.ID) > 64 || seenIDs[t.ID] {
			return fmt.Errorf("tile %d has invalid or duplicate id %q", i, t.ID)
		}
		seenIDs[t.ID] = true
		if t.ColSpan <= 0 {
			t.ColSpan = 1
		}
		if t.RowSpan <= 0 {
			t.RowSpan = 1
		}
		if t.ColSpan > 2 || t.RowSpan > 2 {
			return fmt.Errorf("tile %q span must be 1 or 2", t.ID)
		}
		if t.Col < 0 || t.Row < 0 || t.Col+t.ColSpan > grid.Cols || t.Row+t.RowSpan > grid.Rows {
			return fmt.Errorf("tile %q out of grid bounds (%dx%d)", t.ID, grid.Cols, grid.Rows)
		}
		for r := t.Row; r < t.Row+t.RowSpan; r++ {
			for c := t.Col; c < t.Col+t.ColSpan; c++ {
				if occupied[r][c] {
					return fmt.Errorf("tile %q overlaps cell (%d,%d)", t.ID, c, r)
				}
				occupied[r][c] = true
			}
		}
		t.Label = strings.TrimSpace(t.Label)
		if len([]rune(t.Label)) > 40 {
			return fmt.Errorf("tile %q label too long", t.ID)
		}
		if !slices.Contains(validColors, t.Color) {
			t.Color = "slate"
		}
		if t.Style != nil {
			if !slices.Contains(validLabelPos, t.Style.LabelPos) {
				t.Style.LabelPos = ""
			}
			if !slices.Contains(validFontSizes, t.Style.FontSize) {
				t.Style.FontSize = ""
			}
			if t.Style.OverlayOpacity < 0 {
				t.Style.OverlayOpacity = 0
			}
			if t.Style.OverlayOpacity > 100 {
				t.Style.OverlayOpacity = 100
			}
			if !slices.Contains(validGlowColors, t.Style.GlowColor) {
				t.Style.GlowColor = ""
			}
		}
		if t.Live != nil {
			if t.Live.Kind == "" {
				t.Live = nil
			} else if !slices.Contains(validLiveKinds, t.Live.Kind) {
				return fmt.Errorf("tile %q has unknown live kind %q", t.ID, t.Live.Kind)
			}
		}
		if t.Slider != nil {
			t.Slider.Kind = strings.TrimSpace(t.Slider.Kind)
			if t.Slider.Kind == "" {
				t.Slider = nil
			} else if !slices.Contains(validSliderKinds, t.Slider.Kind) {
				return fmt.Errorf("tile %q has unknown slider kind %q", t.ID, t.Slider.Kind)
			} else {
				if t.Slider.Max <= t.Slider.Min {
					t.Slider.Min = 0
					t.Slider.Max = 100
				}
				if t.Slider.Step <= 0 {
					t.Slider.Step = 2
				}
			}
		}
		if t.Toggle != nil && t.Toggle.Enabled {
			t.Toggle.LabelOn = strings.TrimSpace(t.Toggle.LabelOn)
			if len([]rune(t.Toggle.LabelOn)) > 40 {
				t.Toggle.LabelOn = string([]rune(t.Toggle.LabelOn)[:40])
			}
			if t.Toggle.ColorOn != "" && !slices.Contains(validColors, t.Toggle.ColorOn) {
				t.Toggle.ColorOn = "emerald"
			}
			if t.Toggle.ActionOn != nil {
				if err := validateAction(t.Toggle.ActionOn, false); err != nil {
					return fmt.Errorf("tile %q toggle actionOn: %w", t.ID, err)
				}
			}
		}
		if err := validateAction(&t.Action, false); err != nil {
			return fmt.Errorf("tile %q action: %w", t.ID, err)
		}
	}
	return nil
}

func validateAction(a *ActionSpec, nested bool) error {
	a.Kind = strings.TrimSpace(a.Kind)
	if a.Kind == "" {
		a.Kind = "none"
	}
	if !slices.Contains(validActionKinds, a.Kind) {
		return fmt.Errorf("unknown action kind %q", a.Kind)
	}
	if nested && (a.Kind == "macro" || a.Kind == "folder" || a.Kind == "back") {
		return fmt.Errorf("action kind %q cannot be nested in a macro", a.Kind)
	}

	switch a.Kind {
	case "none", "back", "weather":
		return nil
	case "hotkey":
		a.Combo = strings.TrimSpace(a.Combo)
		if a.Combo == "" || len(a.Combo) > 100 {
			return errors.New("hotkey requires a key combination")
		}
	case "macro":
		if len(a.Steps) == 0 || len(a.Steps) > MaxMacroSteps {
			return fmt.Errorf("macro requires 1..%d steps", MaxMacroSteps)
		}
		for i := range a.Steps {
			if a.Steps[i].DelayMs < 0 || a.Steps[i].DelayMs > MaxDelayMs {
				return fmt.Errorf("macro step %d delay out of range", i)
			}
			if err := validateAction(&a.Steps[i].Action, true); err != nil {
				return fmt.Errorf("macro step %d: %w", i, err)
			}
		}
	case "text":
		if len(a.Text) == 0 || len(a.Text) > MaxTextLen {
			return fmt.Errorf("text length must be 1..%d bytes", MaxTextLen)
		}
	case "app":
		a.Target = strings.TrimSpace(a.Target)
		if a.Target == "" || len(a.Target) > 1024 || strings.ContainsRune(a.Target, '\x00') {
			return errors.New("app requires a valid executable or target path")
		}
		if len(a.Args) > 2048 || strings.ContainsRune(a.Args, '\x00') || strings.ContainsRune(a.WorkingDir, '\x00') {
			return errors.New("invalid app arguments or working directory")
		}
	case "url":
		a.Target = strings.TrimSpace(a.Target)
		u, err := url.Parse(a.Target)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || len(a.Target) > 2048 {
			return errors.New("url must be a valid http or https link")
		}
	case "script":
		if !slices.Contains(validShells, a.Shell) {
			return fmt.Errorf("unsupported shell %q", a.Shell)
		}
		if a.Shell == "" {
			a.Shell = "powershell"
		}
		if strings.TrimSpace(a.Script) == "" || len(a.Script) > MaxScriptLen {
			return errors.New("script content is required")
		}
	case "media":
		if !slices.Contains(validMediaTargets, a.Target) {
			return fmt.Errorf("unknown media target %q", a.Target)
		}
		if a.Volume < 0 {
			a.Volume = 0
		}
		if a.Volume > 100 {
			a.Volume = 100
		}
	case "mic":
		if !slices.Contains(validMicTargets, a.Target) {
			return fmt.Errorf("unknown mic target %q", a.Target)
		}
		if a.Target == "" {
			a.Target = "toggle"
		}
	case "system":
		if !slices.Contains(validSystemTargets, a.Target) {
			return fmt.Errorf("unknown system target %q", a.Target)
		}
	case "webhook":
		a.Target = strings.TrimSpace(a.Target)
		u, err := url.Parse(a.Target)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || len(a.Target) > 2048 {
			return errors.New("webhook requires a valid http or https URL")
		}
		if a.Method == "" {
			a.Method = "POST"
		}
		a.Method = strings.ToUpper(a.Method)
		if !slices.Contains([]string{"GET", "POST", "PUT", "PATCH", "DELETE"}, a.Method) {
			return fmt.Errorf("unsupported webhook method %q", a.Method)
		}
	case "folder", "page", "profile":
		a.Target = strings.TrimSpace(a.Target)
		if a.Target == "" {
			return fmt.Errorf("%s action requires a target id", a.Kind)
		}
	case "pomodoro":
		if !slices.Contains(validPomodoroTargets, a.Target) {
			return fmt.Errorf("unknown pomodoro target %q", a.Target)
		}
		if a.Target == "" {
			a.Target = "toggle"
		}
	case "app_audio":
		a.AppName = strings.TrimSpace(a.AppName)
		if a.AppName == "" {
			return errors.New("app_audio requires an application process name")
		}
		if a.Target == "" {
			a.Target = "mute"
		}
		if !slices.Contains(validAppAudioTargets, a.Target) {
			return fmt.Errorf("unknown app_audio target %q", a.Target)
		}
		if a.Volume < 0 {
			a.Volume = 0
		}
		if a.Volume > 100 {
			a.Volume = 100
		}
	case "audio_device":
		a.Target = strings.TrimSpace(a.Target)
		if a.Target == "" {
			a.Target = "cycle"
		}
	case "soundboard":
		a.Target = strings.TrimSpace(a.Target)
		if a.Target == "" {
			return errors.New("soundboard requires a sound clip id or stop_all")
		}
		if a.Volume <= 0 || a.Volume > 100 {
			a.Volume = 90
		}
	case "obs":
		a.Target = strings.TrimSpace(a.Target)
		if !slices.Contains(validOBSTargets, a.Target) {
			return fmt.Errorf("unknown obs target %q", a.Target)
		}
	case "ha":
		a.Target = strings.TrimSpace(a.Target)
		if a.Target == "" {
			return errors.New("ha requires an entity_id (e.g. light.desk)")
		}
		if strings.TrimSpace(a.Args) == "" {
			a.Args = "toggle"
		}
	case "ai_quick":
		a.Text = strings.TrimSpace(a.Text)
		if a.Text == "" || len(a.Text) > MaxTextLen {
			return errors.New("ai_quick requires a prompt instruction")
		}
	case "minimize_app", "close_app", "pin_window":
		a.AppName = strings.TrimSpace(a.AppName)
	case "maximize_app":
		a.AppName = strings.TrimSpace(a.AppName)
		a.Target = strings.TrimSpace(a.Target)
		if a.Target != "" && a.Target != "toggle" && a.Target != "maximize" {
			return fmt.Errorf("unknown maximize_app mode %q", a.Target)
		}
		if a.Target == "" {
			a.Target = "toggle"
		}
	case "switch_app":
		a.AppName = strings.TrimSpace(a.AppName)
		a.Target = strings.TrimSpace(a.Target)
		if !slices.Contains(validSwitchAppTargets, a.Target) {
			return fmt.Errorf("unknown switch_app target %q", a.Target)
		}
		if a.Target == "" {
			if a.AppName != "" {
				a.Target = "focus"
			} else {
				a.Target = "last"
			}
		}
		if a.Target == "focus" && a.AppName == "" {
			return errors.New("switch_app focus mode requires an application name")
		}
	case "snap_window":
		a.Target = strings.TrimSpace(a.Target)
		if !slices.Contains(validSnapTargets, a.Target) {
			return fmt.Errorf("unknown snap_window target %q", a.Target)
		}
		if a.Target == "" {
			a.Target = "left"
		}
	case "switch_tab":
		a.Target = strings.TrimSpace(a.Target)
		if !slices.Contains(validSwitchTabTargets, a.Target) {
			return fmt.Errorf("unknown switch_tab target %q", a.Target)
		}
		if a.Target == "" {
			a.Target = "next"
		}
	case "virtual_desktop":
		a.Target = strings.TrimSpace(a.Target)
		if !slices.Contains(validVirtualDesktopTargets, a.Target) {
			return fmt.Errorf("unknown virtual_desktop target %q", a.Target)
		}
		if a.Target == "" {
			a.Target = "right"
		}
	}
	return nil
}
