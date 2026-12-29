package deck

// DefaultConfig creates the default Stream Deck control pages (shown from Page 2 onward,
// right after the fixed StatHop-style Page 1 Overview Board).
func DefaultConfig() Config {
	return Config{
		SchemaVersion:   SchemaVersion,
		Version:         1,
		ActiveProfileID: "general",
		Profiles: []Profile{
			{
				ID:   "general",
				Name: "Điều khiển chung",
				Grid: GridSpec{Cols: 5, Rows: 3},
				Pages: []Page{
					{
						ID:   "controls",
						Name: "Điều khiển",
						Tiles: []Tile{
							// Row 0: Mic · Prev · Play/Pause · Next · Mute Loa
							{
								ID: "c2-mic", Col: 0, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Mic", Color: "emerald",
								Icon:   IconSpec{Type: "builtin", Value: "mic"},
								Live:   &LiveSpec{Kind: "mic"},
								Action: ActionSpec{Kind: "mic", Target: "toggle"},
							},
							{
								ID: "c2-prev", Col: 1, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Bài trước", Color: "slate",
								Icon:   IconSpec{Type: "builtin", Value: "prev"},
								Action: ActionSpec{Kind: "media", Target: "previous"},
							},
							{
								ID: "c2-play", Col: 2, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Phát / Dừng", Color: "indigo",
								Icon:   IconSpec{Type: "builtin", Value: "play"},
								Action: ActionSpec{Kind: "media", Target: "play_pause"},
							},
							{
								ID: "c2-next", Col: 3, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Bài sau", Color: "slate",
								Icon:   IconSpec{Type: "builtin", Value: "next"},
								Action: ActionSpec{Kind: "media", Target: "next"},
							},
							{
								ID: "c2-mute", Col: 4, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Tắt loa", Color: "rose",
								Icon:   IconSpec{Type: "builtin", Value: "volume-mute"},
								Action: ActionSpec{Kind: "media", Target: "mute"},
							},
							// Row 1: Vol - · Vol + · Chụp màn · Desktop · Cửa sổ
							{
								ID: "c2-vol-down", Col: 0, Row: 1, ColSpan: 1, RowSpan: 1,
								Label: "Âm -", Color: "slate",
								Icon:   IconSpec{Type: "builtin", Value: "volume-down"},
								Action: ActionSpec{Kind: "media", Target: "volume_down"},
							},
							{
								ID: "c2-vol-up", Col: 1, Row: 1, ColSpan: 1, RowSpan: 1,
								Label: "Âm +", Color: "slate",
								Icon:   IconSpec{Type: "builtin", Value: "volume-up"},
								Action: ActionSpec{Kind: "media", Target: "volume_up"},
							},
							{
								ID: "c2-screenshot", Col: 2, Row: 1, ColSpan: 1, RowSpan: 1,
								Label: "Chụp màn", Color: "teal",
								Icon:   IconSpec{Type: "builtin", Value: "camera"},
								Action: ActionSpec{Kind: "system", Target: "screenshot"},
							},
							{
								ID: "c2-desktop", Col: 3, Row: 1, ColSpan: 1, RowSpan: 1,
								Label: "Desktop", Color: "teal",
								Icon:   IconSpec{Type: "builtin", Value: "monitor"},
								Action: ActionSpec{Kind: "system", Target: "desktop"},
							},
							{
								ID: "c2-taskview", Col: 4, Row: 1, ColSpan: 1, RowSpan: 1,
								Label: "Cửa sổ", Color: "indigo",
								Icon:   IconSpec{Type: "builtin", Value: "layers"},
								Action: ActionSpec{Kind: "hotkey", Combo: "Win+Tab"},
							},
							// Row 2: Terminal · Explorer · Hệ thống · Coding · Stream
							{
								ID: "c2-term", Col: 0, Row: 2, ColSpan: 1, RowSpan: 1,
								Label: "Terminal", Color: "obsidian",
								Icon:   IconSpec{Type: "builtin", Value: "terminal"},
								Action: ActionSpec{Kind: "app", Target: "wt.exe"},
							},
							{
								ID: "c2-explorer", Col: 1, Row: 2, ColSpan: 1, RowSpan: 1,
								Label: "Explorer", Color: "amber",
								Icon:   IconSpec{Type: "builtin", Value: "folder"},
								Action: ActionSpec{Kind: "hotkey", Combo: "Win+E"},
							},
							{
								ID: "c2-folder-sys", Col: 2, Row: 2, ColSpan: 1, RowSpan: 1,
								Label: "Hệ thống", Color: "violet",
								Icon:   IconSpec{Type: "builtin", Value: "power"},
								Action: ActionSpec{Kind: "folder", Target: "sys-folder"},
							},
							{
								ID: "c2-to-coding", Col: 3, Row: 2, ColSpan: 1, RowSpan: 1,
								Label: "Coding", Color: "blue",
								Icon:   IconSpec{Type: "builtin", Value: "code"},
								Action: ActionSpec{Kind: "profile", Target: "coding"},
							},
							{
								ID: "c2-to-stream", Col: 4, Row: 2, ColSpan: 1, RowSpan: 1,
								Label: "Stream", Color: "crimson",
								Icon:   IconSpec{Type: "builtin", Value: "video"},
								Action: ActionSpec{Kind: "profile", Target: "stream"},
							},
						},
					},
					{
						ID:   "apps",
						Name: "Ứng dụng & Web",
						Tiles: []Tile{
							{
								ID: "a-github", Col: 0, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "GitHub", Color: "slate",
								Icon:   IconSpec{Type: "builtin", Value: "globe"},
								Action: ActionSpec{Kind: "url", Target: "https://github.com"},
							},
							{
								ID: "a-youtube", Col: 1, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "YouTube", Color: "crimson",
								Icon:   IconSpec{Type: "builtin", Value: "play"},
								Action: ActionSpec{Kind: "url", Target: "https://www.youtube.com"},
							},
							{
								ID: "a-calc", Col: 2, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Máy tính", Color: "slate",
								Icon:   IconSpec{Type: "builtin", Value: "grid"},
								Action: ActionSpec{Kind: "app", Target: "calc.exe"},
							},
							{
								ID: "a-taskmgr", Col: 3, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Task Mgr", Color: "indigo",
								Icon:   IconSpec{Type: "builtin", Value: "cpu"},
								Action: ActionSpec{Kind: "hotkey", Combo: "Ctrl+Shift+Esc"},
							},
							{
								ID: "a-lock", Col: 4, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Khóa PC", Color: "amber",
								Icon:   IconSpec{Type: "builtin", Value: "lock"},
								Action: ActionSpec{Kind: "system", Target: "lock"},
							},
						},
					},
				},
				Folders: map[string]Folder{
					"sys-folder": {
						ID:   "sys-folder",
						Name: "Hệ thống",
						Grid: GridSpec{Cols: 5, Rows: 3},
						Tiles: []Tile{
							{
								ID: "sf-back", Col: 0, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Quay lại", Color: "slate",
								Icon:   IconSpec{Type: "builtin", Value: "back"},
								Action: ActionSpec{Kind: "back"},
							},
							{
								ID: "sf-lock", Col: 1, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Khóa PC", Color: "amber",
								Icon:   IconSpec{Type: "builtin", Value: "lock"},
								Action: ActionSpec{Kind: "system", Target: "lock"},
							},
							{
								ID: "sf-desktop", Col: 2, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Desktop", Color: "teal",
								Icon:   IconSpec{Type: "builtin", Value: "monitor"},
								Action: ActionSpec{Kind: "system", Target: "desktop"},
							},
							{
								ID: "sf-sleep", Col: 3, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Ngủ (Sleep)", Color: "indigo",
								Icon:   IconSpec{Type: "builtin", Value: "moon"},
								Action: ActionSpec{Kind: "system", Target: "sleep", Confirm: true},
							},
							{
								ID: "sf-shutdown", Col: 4, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Tắt máy", Color: "crimson",
								Icon:   IconSpec{Type: "builtin", Value: "power"},
								Action: ActionSpec{Kind: "system", Target: "shutdown", Confirm: true},
							},
						},
					},
				},
			},
			{
				ID:           "coding",
				Name:         "Lập trình (Coding)",
				MatchProcess: "Code.exe",
				Grid:         GridSpec{Cols: 5, Rows: 3},
				Pages: []Page{
					{
						ID:   "dev-main",
						Name: "Dev Tools",
						Tiles: []Tile{
							{
								ID: "c-home", Col: 0, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Điều khiển", Color: "slate",
								Icon:   IconSpec{Type: "builtin", Value: "home"},
								Action: ActionSpec{Kind: "profile", Target: "general"},
							},
							{
								ID: "c-palette", Col: 1, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Cmd Palette", Color: "blue",
								Icon:   IconSpec{Type: "builtin", Value: "command"},
								Action: ActionSpec{Kind: "hotkey", Combo: "Ctrl+Shift+P"},
							},
							{
								ID: "c-term", Col: 2, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Toggle Term", Color: "obsidian",
								Icon:   IconSpec{Type: "builtin", Value: "terminal"},
								Action: ActionSpec{Kind: "hotkey", Combo: "Ctrl+`"},
							},
							{
								ID: "c-format", Col: 3, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Format", Color: "violet",
								Icon:   IconSpec{Type: "builtin", Value: "sparkles"},
								Action: ActionSpec{Kind: "hotkey", Combo: "Shift+Alt+F"},
							},
							{
								ID: "c-save-all", Col: 4, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Lưu & Run", Color: "emerald",
								Icon: IconSpec{Type: "builtin", Value: "zap"},
								Action: ActionSpec{
									Kind: "macro",
									Steps: []MacroStep{
										{Action: ActionSpec{Kind: "hotkey", Combo: "Ctrl+S"}},
										{DelayMs: 150, Action: ActionSpec{Kind: "hotkey", Combo: "F5"}},
									},
								},
							},
							{
								ID: "c-git-status", Col: 0, Row: 1, ColSpan: 1, RowSpan: 1,
								Label: "git status", Color: "teal",
								Icon:   IconSpec{Type: "builtin", Value: "git"},
								Action: ActionSpec{Kind: "text", Text: "git status\n"},
							},
							{
								ID: "c-git-pull", Col: 1, Row: 1, ColSpan: 1, RowSpan: 1,
								Label: "git pull", Color: "teal",
								Icon:   IconSpec{Type: "builtin", Value: "download"},
								Action: ActionSpec{Kind: "text", Text: "git pull --rebase\n"},
							},
							{
								ID: "c-comment", Col: 2, Row: 1, ColSpan: 1, RowSpan: 1,
								Label: "Comment", Color: "slate",
								Icon:   IconSpec{Type: "builtin", Value: "code"},
								Action: ActionSpec{Kind: "hotkey", Combo: "Ctrl+/"},
							},
							{
								ID: "c-find", Col: 3, Row: 1, ColSpan: 1, RowSpan: 1,
								Label: "Tìm dự án", Color: "indigo",
								Icon:   IconSpec{Type: "builtin", Value: "search"},
								Action: ActionSpec{Kind: "hotkey", Combo: "Ctrl+Shift+F"},
							},
							{
								ID: "c-mic", Col: 4, Row: 1, ColSpan: 1, RowSpan: 1,
								Label: "Mic", Color: "emerald",
								Icon:   IconSpec{Type: "builtin", Value: "mic"},
								Live:   &LiveSpec{Kind: "mic"},
								Action: ActionSpec{Kind: "mic", Target: "toggle"},
							},
							{
								ID: "c-undo", Col: 0, Row: 2, ColSpan: 1, RowSpan: 1,
								Label: "Undo", Color: "slate",
								Icon:   IconSpec{Type: "builtin", Value: "undo"},
								Action: ActionSpec{Kind: "hotkey", Combo: "Ctrl+Z"},
							},
							{
								ID: "c-redo", Col: 1, Row: 2, ColSpan: 1, RowSpan: 1,
								Label: "Redo", Color: "slate",
								Icon:   IconSpec{Type: "builtin", Value: "redo"},
								Action: ActionSpec{Kind: "hotkey", Combo: "Ctrl+Y"},
							},
							{
								ID: "c-cpu", Col: 2, Row: 2, ColSpan: 1, RowSpan: 1,
								Label: "CPU", Color: "slate",
								Icon:   IconSpec{Type: "builtin", Value: "cpu"},
								Live:   &LiveSpec{Kind: "cpu"},
								Action: ActionSpec{Kind: "none"},
							},
							{
								ID: "c-pomodoro", Col: 3, Row: 2, ColSpan: 2, RowSpan: 1,
								Label: "Focus Timer", Color: "amber",
								Icon:   IconSpec{Type: "builtin", Value: "timer"},
								Live:   &LiveSpec{Kind: "pomodoro"},
								Action: ActionSpec{Kind: "pomodoro", Target: "toggle"},
							},
						},
					},
				},
			},
			{
				ID:           "stream",
				Name:         "Stream & Sáng tạo",
				MatchProcess: "obs64.exe",
				Grid:         GridSpec{Cols: 5, Rows: 3},
				Pages: []Page{
					{
						ID:   "stream-main",
						Name: "Live Control",
						Tiles: []Tile{
							{
								ID: "s-home", Col: 0, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Điều khiển", Color: "slate",
								Icon:   IconSpec{Type: "builtin", Value: "home"},
								Action: ActionSpec{Kind: "profile", Target: "general"},
							},
							{
								ID: "s-scene1", Col: 1, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Scene 1", Sublabel: "F13", Color: "blue",
								Icon:   IconSpec{Type: "builtin", Value: "video"},
								Action: ActionSpec{Kind: "hotkey", Combo: "F13"},
							},
							{
								ID: "s-scene2", Col: 2, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Scene 2", Sublabel: "F14", Color: "indigo",
								Icon:   IconSpec{Type: "builtin", Value: "monitor"},
								Action: ActionSpec{Kind: "hotkey", Combo: "F14"},
							},
							{
								ID: "s-scene3", Col: 3, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "BRB", Sublabel: "F15", Color: "amber",
								Icon:   IconSpec{Type: "builtin", Value: "coffee"},
								Action: ActionSpec{Kind: "hotkey", Combo: "F15"},
							},
							{
								ID: "s-rec", Col: 4, Row: 0, ColSpan: 1, RowSpan: 1,
								Label: "Ghi hình", Sublabel: "F16", Color: "crimson",
								Icon:   IconSpec{Type: "builtin", Value: "record"},
								Action: ActionSpec{Kind: "hotkey", Combo: "F16"},
							},
							{
								ID: "s-mic", Col: 0, Row: 1, ColSpan: 2, RowSpan: 1,
								Label: "Mic Chính", Color: "emerald",
								Icon:   IconSpec{Type: "builtin", Value: "mic"},
								Live:   &LiveSpec{Kind: "mic"},
								Action: ActionSpec{Kind: "mic", Target: "toggle"},
							},
							{
								ID: "s-replay", Col: 2, Row: 1, ColSpan: 1, RowSpan: 1,
								Label: "Replay", Sublabel: "F17", Color: "violet",
								Icon:   IconSpec{Type: "builtin", Value: "sparkles"},
								Action: ActionSpec{Kind: "hotkey", Combo: "F17"},
							},
							{
								ID: "s-media", Col: 3, Row: 1, ColSpan: 2, RowSpan: 1,
								Label: "Nhạc nền", Color: "teal",
								Icon:   IconSpec{Type: "builtin", Value: "music"},
								Live:   &LiveSpec{Kind: "media"},
								Action: ActionSpec{Kind: "media", Target: "play_pause"},
							},
							{
								ID: "s-vol-down", Col: 0, Row: 2, ColSpan: 1, RowSpan: 1,
								Label: "Âm -", Color: "slate",
								Icon:   IconSpec{Type: "builtin", Value: "volume-down"},
								Action: ActionSpec{Kind: "media", Target: "volume_down"},
							},
							{
								ID: "s-vol-up", Col: 1, Row: 2, ColSpan: 1, RowSpan: 1,
								Label: "Âm +", Color: "slate",
								Icon:   IconSpec{Type: "builtin", Value: "volume-up"},
								Action: ActionSpec{Kind: "media", Target: "volume_up"},
							},
							{
								ID: "s-mute", Col: 2, Row: 2, ColSpan: 1, RowSpan: 1,
								Label: "Tắt loa", Color: "rose",
								Icon:   IconSpec{Type: "builtin", Value: "volume-mute"},
								Action: ActionSpec{Kind: "media", Target: "mute"},
							},
							{
								ID: "s-shot", Col: 3, Row: 2, ColSpan: 1, RowSpan: 1,
								Label: "Chụp màn", Color: "teal",
								Icon:   IconSpec{Type: "builtin", Value: "camera"},
								Action: ActionSpec{Kind: "system", Target: "screenshot"},
							},
							{
								ID: "s-lock", Col: 4, Row: 2, ColSpan: 1, RowSpan: 1,
								Label: "Khóa PC", Color: "amber",
								Icon:   IconSpec{Type: "builtin", Value: "lock"},
								Action: ActionSpec{Kind: "system", Target: "lock"},
							},
						},
					},
				},
			},
		},
	}
}
