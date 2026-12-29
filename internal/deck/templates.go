package deck

import (
	"fmt"
	"strings"
)

// ProfileTemplate describes an installable, job-specific Smart Profile preset
// with pre-configured MatchProcess Auto-Switch rules and tailored 5x3 key layouts.
type ProfileTemplate struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	NameEn        string   `json:"nameEn"`
	Category      string   `json:"category"`
	CategoryEn    string   `json:"categoryEn"`
	AppLabel      string   `json:"appLabel"`
	MatchProcess  string   `json:"matchProcess"`
	Icon          string   `json:"icon"`
	Description   string   `json:"description"`
	DescriptionEn string   `json:"descriptionEn"`
	Highlights    []string `json:"highlights"`
	HighlightsEn  []string `json:"highlightsEn"`
	PageCount     int      `json:"pageCount"`
	TileCount     int      `json:"tileCount"`
}

func hkTile(id string, col, row int, label, sub, color, icon, combo string) Tile {
	return Tile{
		ID: id, Col: col, Row: row, ColSpan: 1, RowSpan: 1,
		Label: label, Sublabel: sub, Color: color,
		Icon:   IconSpec{Type: "builtin", Value: icon},
		Action: ActionSpec{Kind: "hotkey", Combo: combo},
	}
}

func actTile(id string, col, row int, label, sub, color, icon string, act ActionSpec, live *LiveSpec) Tile {
	return Tile{
		ID: id, Col: col, Row: row, ColSpan: 1, RowSpan: 1,
		Label: label, Sublabel: sub, Color: color,
		Icon:   IconSpec{Type: "builtin", Value: icon},
		Live:   live,
		Action: act,
	}
}

type templateEntry struct {
	meta    ProfileTemplate
	builder func() Profile
}

var templateCatalog = []templateEntry{
	{
		meta: ProfileTemplate{
			ID:            "premiere",
			Name:          "Edit Video · Premiere Pro",
			NameEn:        "Video Editing · Premiere Pro",
			Category:      "Edit Video",
			CategoryEn:    "Video Editing",
			AppLabel:      "Adobe Premiere Pro",
			MatchProcess:  "Adobe Premiere Pro.exe",
			Icon:          "clapperboard",
			Description:   "2 trang phím tắt cắt dựng thực chiến: dao cắt, Ripple Delete, J/K/L, tách Audio, Zoom Timeline, chuyển cảnh & xuất video.",
			DescriptionEn: "2 pages of editing shortcuts: Razor, Cut at Playhead, Ripple Delete, J/K/L shuttle, Unlink Audio, Timeline Zoom, Transitions & Export.",
			Highlights:    []string{"Cắt Ctrl+K", "Ripple Del", "Tua J / L", "Zoom +/-", "Tách Audio", "Xuất Ctrl+M"},
			HighlightsEn:  []string{"Cut Ctrl+K", "Ripple Del", "J / L Shuttle", "Zoom +/-", "Unlink Audio", "Export Ctrl+M"},
		},
		builder: func() Profile {
			return Profile{
				ID:           "tpl-premiere",
				Name:         "Premiere Pro",
				MatchProcess: "Adobe Premiere Pro.exe",
				Grid:         GridSpec{Cols: 5, Rows: 3},
				Pages: []Page{
					{
						ID:   "pr-edit",
						Name: "Cắt dựng",
						Tiles: []Tile{
							hkTile("pr-v", 0, 0, "Chọn (V)", "Selection", "slate", "command", "V"),
							hkTile("pr-c", 1, 0, "Dao cắt (C)", "Razor", "slate", "scissors", "C"),
							hkTile("pr-cut", 2, 0, "Cắt đầu phát", "Ctrl+K", "amber", "zap", "Ctrl+K"),
							hkTile("pr-rdel", 3, 0, "Ripple Del", "Shift+Del", "rose", "trash", "Shift+Delete"),
							hkTile("pr-undo", 4, 0, "Hoàn tác", "Ctrl+Z", "slate", "undo", "Ctrl+Z"),

							hkTile("pr-j", 0, 1, "Tua lùi (J)", "Rewind", "slate", "prev", "J"),
							hkTile("pr-play", 1, 1, "Phát / Dừng", "Space", "blue", "play", "Space"),
							hkTile("pr-l", 2, 1, "Tua nhanh (L)", "Forward", "slate", "next", "L"),
							hkTile("pr-m", 3, 1, "Marker (M)", "Đánh dấu", "violet", "star", "M"),
							hkTile("pr-zin", 4, 1, "Zoom +", "Phóng to", "slate", "maximize", "="),

							hkTile("pr-unlink", 0, 2, "Tách Audio", "Ctrl+L", "teal", "audio-lines", "Ctrl+L"),
							hkTile("pr-snap", 1, 2, "Snap (S)", "Hút dính", "slate", "sliders", "S"),
							hkTile("pr-zout", 2, 2, "Zoom -", "Thu nhỏ", "slate", "minimize", "-"),
							hkTile("pr-save", 3, 2, "Lưu nhanh", "Ctrl+S", "emerald", "save", "Ctrl+S"),
							hkTile("pr-exp", 4, 2, "Xuất Video", "Ctrl+M", "indigo", "download", "Ctrl+M"),
						},
					},
					{
						ID:   "pr-fx",
						Name: "Hiệu ứng & Phụ",
						Tiles: []Tile{
							hkTile("pr-in", 0, 0, "Mark In (I)", "Điểm đầu", "slate", "prev", "I"),
							hkTile("pr-out", 1, 0, "Mark Out (O)", "Điểm cuối", "slate", "next", "O"),
							hkTile("pr-clrio", 2, 0, "Xóa In/Out", "Ctrl+Shift+X", "slate", "x-square", "Ctrl+Shift+X"),
							hkTile("pr-trans", 3, 0, "Chuyển cảnh", "Ctrl+D", "violet", "sparkles", "Ctrl+D"),
							hkTile("pr-afade", 4, 0, "Audio Fade", "Ctrl+Shift+D", "teal", "music", "Ctrl+Shift+D"),

							hkTile("pr-speed", 0, 1, "Tốc độ Clip", "Ctrl+R", "amber", "timer", "Ctrl+R"),
							hkTile("pr-en", 1, 1, "Bật/Tắt Clip", "Shift+E", "slate", "layers", "Shift+E"),
							hkTile("pr-full", 2, 1, "Toàn khung", "Phím `", "slate", "monitor", "`"),
							hkTile("pr-redo", 3, 1, "Làm lại", "Ctrl+Shift+Z", "slate", "redo", "Ctrl+Shift+Z"),
							hkTile("pr-copy", 4, 1, "Sao chép", "Ctrl+C", "slate", "clipboard", "Ctrl+C"),

							hkTile("pr-pattr", 0, 2, "Dán hiệu ứng", "Ctrl+Alt+V", "indigo", "paste", "Ctrl+Alt+V"),
							actTile("pr-sw", 1, 2, "Chuyển App", "Alt+Tab", "blue", "arrow-left-right", ActionSpec{Kind: "switch_app", Target: "last"}, nil),
							actTile("pr-min", 2, 2, "Thu nhỏ", "Minimize", "slate", "minimize", ActionSpec{Kind: "minimize_app"}, nil),
							actTile("pr-mic", 3, 2, "Mic", "Live", "emerald", "mic", ActionSpec{Kind: "mic", Target: "toggle"}, &LiveSpec{Kind: "mic"}),
							actTile("pr-p1", 4, 2, "Cắt dựng", "Trang 1", "slate", "back", ActionSpec{Kind: "page", Target: "pr-edit"}, nil),
						},
					},
				},
			}
		},
	},
	{
		meta: ProfileTemplate{
			ID:            "capcut",
			Name:          "Edit Video · CapCut PC",
			NameEn:        "Video Editing · CapCut PC",
			Category:      "Edit Video",
			CategoryEn:    "Video Editing",
			AppLabel:      "CapCut PC",
			MatchProcess:  "CapCut.exe",
			Icon:          "film",
			Description:   "Bộ phím dựng video nhanh trên CapCut PC: cắt Ctrl+B, xóa trái/phải Q/W, tách âm thanh, phóng thu timeline & xuất video.",
			DescriptionEn: "Fast CapCut PC editing deck: Split Ctrl+B, Ripple Left/Right Q/W, Extract Audio, Snap Magnet, Timeline Zoom & Export.",
			Highlights:    []string{"Cắt Ctrl+B", "Xóa trái Q", "Xóa phải W", "Tách Audio", "Xuất Ctrl+E"},
			HighlightsEn:  []string{"Split Ctrl+B", "Trim Left Q", "Trim Right W", "Extract Audio", "Export Ctrl+E"},
		},
		builder: func() Profile {
			return Profile{
				ID:           "tpl-capcut",
				Name:         "CapCut PC",
				MatchProcess: "CapCut.exe",
				Grid:         GridSpec{Cols: 5, Rows: 3},
				Pages: []Page{{
					ID:   "cc-main",
					Name: "Dựng nhanh",
					Tiles: []Tile{
						hkTile("cc-sel", 0, 0, "Chọn (A)", "Select", "slate", "command", "A"),
						hkTile("cc-cut", 1, 0, "Cắt Clip", "Ctrl+B", "amber", "scissors", "Ctrl+B"),
						hkTile("cc-dl", 2, 0, "Xóa trái (Q)", "Ripple Left", "rose", "trash", "Q"),
						hkTile("cc-dr", 3, 0, "Xóa phải (W)", "Ripple Right", "rose", "trash", "W"),
						hkTile("cc-undo", 4, 0, "Hoàn tác", "Ctrl+Z", "slate", "undo", "Ctrl+Z"),

						hkTile("cc-prev", 0, 1, "Khung trước", "Left", "slate", "prev", "Left"),
						hkTile("cc-play", 1, 1, "Phát / Dừng", "Space", "blue", "play", "Space"),
						hkTile("cc-next", 2, 1, "Khung sau", "Right", "slate", "next", "Right"),
						hkTile("cc-aud", 3, 1, "Tách Audio", "Ctrl+Shift+S", "teal", "audio-lines", "Ctrl+Shift+S"),
						hkTile("cc-snap", 4, 1, "Hút Snap (N)", "Magnet", "slate", "sliders", "N"),

						hkTile("cc-zin", 0, 2, "Zoom +", "Ctrl+=", "slate", "maximize", "Ctrl+="),
						hkTile("cc-zout", 1, 2, "Zoom -", "Ctrl+-", "slate", "minimize", "Ctrl+-"),
						hkTile("cc-redo", 2, 2, "Làm lại", "Ctrl+Shift+Z", "slate", "redo", "Ctrl+Shift+Z"),
						actTile("cc-sw", 3, 2, "Chuyển App", "Alt+Tab", "slate", "arrow-left-right", ActionSpec{Kind: "switch_app", Target: "last"}, nil),
						hkTile("cc-exp", 4, 2, "Xuất Video", "Ctrl+E", "indigo", "download", "Ctrl+E"),
					},
				}},
			}
		},
	},
	{
		meta: ProfileTemplate{
			ID:            "photoshop",
			Name:          "Thiết kế · Adobe Photoshop",
			NameEn:        "Design · Adobe Photoshop",
			Category:      "Thiết kế",
			CategoryEn:    "Design",
			AppLabel:      "Adobe Photoshop",
			MatchProcess:  "Photoshop.exe",
			Icon:          "palette",
			Description:   "Bộ phím chỉnh ảnh chuyên nghiệp: công cụ Move/Brush/Tẩy/Text, Transform, quản lý Layer, chỉnh cỡ cọ & xuất ảnh.",
			DescriptionEn: "Photo editing shortcuts: Move/Brush/Eraser/Text tools, Free Transform, New/Duplicate/Merge Layers, Brush size & Export As.",
			Highlights:    []string{"Transform Ctrl+T", "Layer mới", "Nhân đôi Ctrl+J", "Cỡ cọ [ / ]", "Xuất Web"},
			HighlightsEn:  []string{"Transform Ctrl+T", "New Layer", "Duplicate Ctrl+J", "Brush [ / ]", "Export As"},
		},
		builder: func() Profile {
			return Profile{
				ID:           "tpl-photoshop",
				Name:         "Photoshop",
				MatchProcess: "Photoshop.exe",
				Grid:         GridSpec{Cols: 5, Rows: 3},
				Pages: []Page{{
					ID:   "ps-main",
					Name: "Chỉnh ảnh",
					Tiles: []Tile{
						hkTile("ps-v", 0, 0, "Move (V)", "Di chuyển", "slate", "command", "V"),
						hkTile("ps-b", 1, 0, "Brush (B)", "Cọ vẽ", "slate", "palette", "B"),
						hkTile("ps-e", 2, 0, "Tẩy (E)", "Eraser", "slate", "crop", "E"),
						hkTile("ps-t", 3, 0, "Chữ (T)", "Text", "slate", "text", "T"),
						hkTile("ps-tr", 4, 0, "Transform", "Ctrl+T", "blue", "maximize", "Ctrl+T"),

						hkTile("ps-nl", 0, 1, "Layer mới", "Ctrl+Shift+N", "indigo", "layers", "Ctrl+Shift+N"),
						hkTile("ps-dup", 1, 1, "Nhân đôi", "Ctrl+J", "violet", "clipboard", "Ctrl+J"),
						hkTile("ps-mrg", 2, 1, "Gộp Layer", "Ctrl+E", "slate", "layers", "Ctrl+E"),
						hkTile("ps-fit", 3, 1, "Vừa khung", "Ctrl+0", "slate", "monitor", "Ctrl+0"),
						hkTile("ps-bp", 4, 1, "Cỡ cọ +", "Phím ]", "slate", "maximize", "]"),

						hkTile("ps-undo", 0, 2, "Hoàn tác", "Ctrl+Z", "slate", "undo", "Ctrl+Z"),
						hkTile("ps-redo", 1, 2, "Làm lại", "Ctrl+Shift+Z", "slate", "redo", "Ctrl+Shift+Z"),
						hkTile("ps-bm", 2, 2, "Cỡ cọ -", "Phím [", "slate", "minimize", "["),
						hkTile("ps-save", 3, 2, "Lưu PSD", "Ctrl+S", "emerald", "save", "Ctrl+S"),
						hkTile("ps-exp", 4, 2, "Xuất ảnh", "Export As", "amber", "download", "Ctrl+Alt+Shift+W"),
					},
				}},
			}
		},
	},
	{
		meta: ProfileTemplate{
			ID:            "figma",
			Name:          "Thiết kế UI · Figma",
			NameEn:        "UI Design · Figma",
			Category:      "Thiết kế",
			CategoryEn:    "Design",
			AppLabel:      "Figma Desktop",
			MatchProcess:  "Figma.exe",
			Icon:          "si-figma",
			Description:   "Tăng tốc thiết kế giao diện trên Figma: Frame, Auto Layout, Component, Copy/Paste Style, ẩn UI và xuất file.",
			DescriptionEn: "Speed up UI workflows in Figma: Frame, Auto Layout, Components, Copy/Paste Properties, Toggle UI & Export.",
			Highlights:    []string{"Auto Layout", "Component", "Copy/Paste Style", "Ẩn UI Ctrl+\\", "Export"},
			HighlightsEn:  []string{"Auto Layout", "Component", "Copy/Paste Style", "Toggle UI", "Export"},
		},
		builder: func() Profile {
			return Profile{
				ID:           "tpl-figma",
				Name:         "Figma UI",
				MatchProcess: "Figma.exe",
				Grid:         GridSpec{Cols: 5, Rows: 3},
				Pages: []Page{{
					ID:   "fg-main",
					Name: "UI Design",
					Tiles: []Tile{
						hkTile("fg-f", 0, 0, "Frame (F)", "Khung", "blue", "grid", "F"),
						hkTile("fg-al", 1, 0, "Auto Layout", "Shift+A", "indigo", "columns-2", "Shift+A"),
						hkTile("fg-cmp", 2, 0, "Component", "Ctrl+Alt+K", "violet", "sparkles", "Ctrl+Alt+K"),
						hkTile("fg-grp", 3, 0, "Nhóm", "Ctrl+G", "slate", "layers", "Ctrl+G"),
						hkTile("fg-ung", 4, 0, "Tách nhóm", "Ctrl+Shift+G", "slate", "layers", "Ctrl+Shift+G"),

						hkTile("fg-eye", 0, 1, "Hút màu (I)", "Eyedropper", "slate", "palette", "I"),
						hkTile("fg-cp", 1, 1, "Copy Style", "Ctrl+Alt+C", "slate", "clipboard", "Ctrl+Alt+C"),
						hkTile("fg-ps", 2, 1, "Paste Style", "Ctrl+Alt+V", "slate", "paste", "Ctrl+Alt+V"),
						hkTile("fg-z100", 3, 1, "Zoom 100%", "Shift+0", "slate", "search", "Shift+0"),
						hkTile("fg-fit", 4, 1, "Vừa khung", "Shift+1", "slate", "monitor", "Shift+1"),

						hkTile("fg-ui", 0, 2, "Ẩn/Hiện UI", "Ctrl+\\", "slate", "panel-top", "Ctrl+\\"),
						hkTile("fg-lock", 1, 2, "Khóa Layer", "Ctrl+Shift+L", "slate", "lock", "Ctrl+Shift+L"),
						hkTile("fg-undo", 2, 2, "Hoàn tác", "Ctrl+Z", "slate", "undo", "Ctrl+Z"),
						actTile("fg-sw", 3, 2, "Chuyển App", "Alt+Tab", "slate", "arrow-left-right", ActionSpec{Kind: "switch_app", Target: "last"}, nil),
						hkTile("fg-exp", 4, 2, "Export", "Ctrl+Shift+E", "emerald", "download", "Ctrl+Shift+E"),
					},
				}},
			}
		},
	},
	{
		meta: ProfileTemplate{
			ID:            "coding",
			Name:          "Lập trình · VS Code / Cursor",
			NameEn:        "Coding · VS Code / Cursor",
			Category:      "Lập trình",
			CategoryEn:    "Development",
			AppLabel:      "VS Code / Cursor",
			MatchProcess:  "Code.exe, Cursor.exe, devenv.exe",
			Icon:          "code",
			Description:   "Phím tắt cốt lõi cho lập trình viên: Command Palette, Quick Open, Terminal, Format, Rename F2, Debug F5 & chia khung.",
			DescriptionEn: "Essential developer keys: Command Palette, Quick Open, Terminal, Format Code, Rename F2, Run/Debug F5 & Split Editor.",
			Highlights:    []string{"Palette Ctrl+Shift+P", "Terminal", "Format Code", "Debug F5", "Rename F2"},
			HighlightsEn:  []string{"Palette Ctrl+Shift+P", "Terminal", "Format Code", "Debug F5", "Rename F2"},
		},
		builder: func() Profile {
			return Profile{
				ID:           "tpl-coding",
				Name:         "VS Code / Cursor",
				MatchProcess: "Code.exe, Cursor.exe, devenv.exe",
				Grid:         GridSpec{Cols: 5, Rows: 3},
				Pages: []Page{{
					ID:   "dev-main",
					Name: "Lập trình",
					Tiles: []Tile{
						hkTile("dv-pal", 0, 0, "Lệnh nhanh", "Ctrl+Shift+P", "blue", "command", "Ctrl+Shift+P"),
						hkTile("dv-open", 1, 0, "Mở File", "Ctrl+P", "indigo", "search", "Ctrl+P"),
						hkTile("dv-find", 2, 0, "Tìm Project", "Ctrl+Shift+F", "slate", "file-text", "Ctrl+Shift+F"),
						hkTile("dv-fmt", 3, 0, "Format Code", "Shift+Alt+F", "violet", "sparkles", "Shift+Alt+F"),
						hkTile("dv-cmt", 4, 0, "Comment", "Ctrl+/", "slate", "code", "Ctrl+/"),

						hkTile("dv-term", 0, 1, "Terminal", "Ctrl+`", "obsidian", "terminal", "Ctrl+`"),
						hkTile("dv-side", 1, 1, "Sidebar", "Ctrl+B", "slate", "panel-top", "Ctrl+B"),
						hkTile("dv-spl", 2, 1, "Chia khung", "Ctrl+\\", "slate", "columns-2", "Ctrl+\\"),
						hkTile("dv-ren", 3, 1, "Đổi tên", "F2", "slate", "text", "F2"),
						hkTile("dv-def", 4, 1, "Định nghĩa", "F12", "slate", "git", "F12"),

						hkTile("dv-run", 0, 2, "Chạy / Debug", "F5", "emerald", "play", "F5"),
						hkTile("dv-stop", 1, 2, "Dừng Debug", "Shift+F5", "rose", "x-square", "Shift+F5"),
						actTile("dv-tab", 2, 2, "Đóng Tab", "Ctrl+W", "slate", "panel-top", ActionSpec{Kind: "switch_tab", Target: "close"}, nil),
						hkTile("dv-save", 3, 2, "Lưu file", "Ctrl+S", "teal", "save", "Ctrl+S"),
						actTile("dv-sw", 4, 2, "Chuyển App", "Alt+Tab", "slate", "arrow-left-right", ActionSpec{Kind: "switch_app", Target: "last"}, nil),
					},
				}},
			}
		},
	},
	{
		meta: ProfileTemplate{
			ID:            "browser",
			Name:          "Trình duyệt & Văn phòng",
			NameEn:        "Browser & Office",
			Category:      "Văn phòng",
			CategoryEn:    "Productivity",
			AppLabel:      "Chrome / Edge / Office",
			MatchProcess:  "chrome.exe, msedge.exe, brave.exe, WINWORD.EXE, EXCEL.EXE",
			Icon:          "globe",
			Description:   "Quản lý Tab trình duyệt siêu tốc, dán chữ không định dạng, chia đôi cửa sổ trái/phải và ghim cửa sổ luôn nổi.",
			DescriptionEn: "Fast browser tab switching, plain-text paste, left/right split-screen snapping, Always-On-Top pin & screenshots.",
			Highlights:    []string{"Tab trước/sau", "Mở lại Tab", "Dán thuần", "Chia đôi màn", "Ghim nổi"},
			HighlightsEn:  []string{"Prev/Next Tab", "Reopen Tab", "Plain Paste", "Split Screen", "Pin On Top"},
		},
		builder: func() Profile {
			return Profile{
				ID:           "tpl-browser",
				Name:         "Web & Văn phòng",
				MatchProcess: "chrome.exe, msedge.exe, brave.exe, WINWORD.EXE, EXCEL.EXE",
				Grid:         GridSpec{Cols: 5, Rows: 3},
				Pages: []Page{{
					ID:   "br-main",
					Name: "Duyệt Web",
					Tiles: []Tile{
						actTile("br-new", 0, 0, "Tab mới", "Ctrl+T", "blue", "panel-top", ActionSpec{Kind: "switch_tab", Target: "new"}, nil),
						actTile("br-prev", 1, 0, "Tab trước", "Ctrl+Shift+Tab", "slate", "prev", ActionSpec{Kind: "switch_tab", Target: "prev"}, nil),
						actTile("br-next", 2, 0, "Tab sau", "Ctrl+Tab", "slate", "next", ActionSpec{Kind: "switch_tab", Target: "next"}, nil),
						actTile("br-cls", 3, 0, "Đóng Tab", "Ctrl+W", "rose", "x-square", ActionSpec{Kind: "switch_tab", Target: "close"}, nil),
						actTile("br-reo", 4, 0, "Mở lại Tab", "Ctrl+Shift+T", "amber", "undo", ActionSpec{Kind: "switch_tab", Target: "reopen"}, nil),

						hkTile("br-rel", 0, 1, "Tải lại", "Ctrl+R", "slate", "refresh", "Ctrl+R"),
						hkTile("br-find", 1, 1, "Tìm kiếm", "Ctrl+F", "slate", "search", "Ctrl+F"),
						hkTile("br-cp", 2, 1, "Sao chép", "Ctrl+C", "slate", "clipboard", "Ctrl+C"),
						hkTile("br-ps", 3, 1, "Dán thuần", "Ctrl+Shift+V", "indigo", "paste", "Ctrl+Shift+V"),
						hkTile("br-undo", 4, 1, "Hoàn tác", "Ctrl+Z", "slate", "undo", "Ctrl+Z"),

						hkTile("br-inc", 0, 2, "Ẩn danh", "Ctrl+Shift+N", "obsidian", "shield", "Ctrl+Shift+N"),
						actTile("br-sl", 1, 2, "Nửa trái", "Win+Left", "slate", "columns-2", ActionSpec{Kind: "snap_window", Target: "left"}, nil),
						actTile("br-sr", 2, 2, "Nửa phải", "Win+Right", "slate", "columns-2", ActionSpec{Kind: "snap_window", Target: "right"}, nil),
						actTile("br-pin", 3, 2, "Ghim nổi", "Always On Top", "violet", "pin", ActionSpec{Kind: "pin_window"}, nil),
						actTile("br-shot", 4, 2, "Chụp màn", "Win+Shift+S", "teal", "camera", ActionSpec{Kind: "system", Target: "screenshot"}, nil),
					},
				}},
			}
		},
	},
	{
		meta: ProfileTemplate{
			ID:            "meeting",
			Name:          "Họp Online & Livestream",
			NameEn:        "Meetings & Livestream",
			Category:      "Họp & Stream",
			CategoryEn:    "Meetings & Stream",
			AppLabel:      "Zoom / Discord / OBS",
			MatchProcess:  "Zoom.exe, Discord.exe, ms-teams.exe, obs64.exe",
			Icon:          "radio",
			Description:   "Kiểm soát tức thì Mic Live, đổi Loa/Tai nghe, OBS Live & Ghi hình, lưu Replay, ghim cửa sổ và điều chỉnh âm lượng.",
			DescriptionEn: "Instant live Mic mute, Speaker/Headset switch, OBS Live & Record, Replay Buffer, Always-On-Top pin & volume controls.",
			Highlights:    []string{"Mic Live", "Đổi Loa/Tai", "OBS Live/REC", "Replay Buffer", "Ghim nổi"},
			HighlightsEn:  []string{"Live Mic", "Audio Switch", "OBS Live/REC", "Replay Buffer", "Pin On Top"},
		},
		builder: func() Profile {
			return Profile{
				ID:           "tpl-meeting",
				Name:         "Họp & Stream",
				MatchProcess: "Zoom.exe, Discord.exe, ms-teams.exe, obs64.exe",
				Grid:         GridSpec{Cols: 5, Rows: 3},
				Pages: []Page{{
					ID:   "mt-main",
					Name: "Live & Họp",
					Tiles: []Tile{
						actTile("mt-mic", 0, 0, "Mic", "Live", "emerald", "mic", ActionSpec{Kind: "mic", Target: "toggle"}, &LiveSpec{Kind: "mic"}),
						actTile("mt-dev", 1, 0, "Đổi Loa/Tai", "Output", "indigo", "headphones", ActionSpec{Kind: "audio_device", Target: "cycle"}, nil),
						actTile("mt-live", 2, 0, "OBS Live", "Stream", "rose", "radio", ActionSpec{Kind: "obs", Target: "toggle_stream"}, &LiveSpec{Kind: "obs_stream"}),
						actTile("mt-rec", 3, 0, "OBS REC", "Ghi hình", "crimson", "record", ActionSpec{Kind: "obs", Target: "toggle_record"}, &LiveSpec{Kind: "obs_record"}),
						actTile("mt-rep", 4, 0, "Lưu Replay", "Highlight", "amber", "trophy", ActionSpec{Kind: "obs", Target: "save_replay"}, nil),

						actTile("mt-vd", 0, 1, "Âm -", "Loa", "slate", "volume-down", ActionSpec{Kind: "media", Target: "volume_down"}, nil),
						actTile("mt-vm", 1, 1, "Tắt loa", "Mute", "rose", "volume-mute", ActionSpec{Kind: "media", Target: "mute"}, nil),
						actTile("mt-vu", 2, 1, "Âm +", "Loa", "slate", "volume-up", ActionSpec{Kind: "media", Target: "volume_up"}, nil),
						actTile("mt-shot", 3, 1, "Chụp màn", "Ghi chú", "teal", "camera", ActionSpec{Kind: "system", Target: "screenshot"}, nil),
						actTile("mt-pin", 4, 1, "Ghim nổi", "Always On Top", "violet", "pin", ActionSpec{Kind: "pin_window"}, nil),

						actTile("mt-sw", 0, 2, "Chuyển App", "Alt+Tab", "blue", "arrow-left-right", ActionSpec{Kind: "switch_app", Target: "last"}, nil),
						actTile("mt-min", 1, 2, "Thu nhỏ", "Minimize", "slate", "minimize", ActionSpec{Kind: "minimize_app"}, nil),
						actTile("mt-max", 2, 2, "Phóng to", "Maximize", "slate", "maximize", ActionSpec{Kind: "maximize_app", Target: "toggle"}, nil),
						actTile("mt-pomo", 3, 2, "Pomodoro", "Tập trung", "amber", "timer", ActionSpec{Kind: "pomodoro", Target: "toggle"}, &LiveSpec{Kind: "pomodoro"}),
						actTile("mt-snd", 4, 2, "Dừng Sound", "Soundboard", "slate", "audio-lines", ActionSpec{Kind: "soundboard", Target: "stop_all", Volume: 90}, nil),
					},
				}},
			}
		},
	},
}

// ListProfileTemplates returns metadata for all built-in Smart Profile templates.
func ListProfileTemplates() []ProfileTemplate {
	out := make([]ProfileTemplate, 0, len(templateCatalog))
	for _, entry := range templateCatalog {
		p := entry.builder()
		m := entry.meta
		m.PageCount = len(p.Pages)
		tiles := 0
		for _, pg := range p.Pages {
			tiles += len(pg.Tiles)
		}
		m.TileCount = tiles
		out = append(out, m)
	}
	return out
}

// BuildProfileTemplate instantiates a copy of a built-in template by ID.
func BuildProfileTemplate(templateID string) (Profile, bool) {
	id := strings.TrimSpace(strings.ToLower(templateID))
	for _, entry := range templateCatalog {
		if entry.meta.ID == id {
			return entry.builder(), true
		}
	}
	return Profile{}, false
}

// InstallTemplates appends one or more templates to cfg, ensuring unique profile IDs
// while avoiding duplicate installs if the user already has that template ID (appending a suffix).
func InstallTemplates(cfg *Config, templateIDs []string) (added []Profile, err error) {
	if cfg == nil {
		return nil, fmt.Errorf("deck config is nil")
	}
	existing := make(map[string]bool, len(cfg.Profiles))
	for _, p := range cfg.Profiles {
		existing[p.ID] = true
	}
	for _, rawID := range templateIDs {
		prof, ok := BuildProfileTemplate(rawID)
		if !ok {
			continue
		}
		if len(cfg.Profiles) >= MaxProfiles {
			return added, fmt.Errorf("đã đạt tối đa %d Profile", MaxProfiles)
		}
		baseID := prof.ID
		baseName := prof.Name
		suffix := 2
		for existing[prof.ID] {
			prof.ID = fmt.Sprintf("%s-%d", baseID, suffix)
			prof.Name = fmt.Sprintf("%s (%d)", baseName, suffix)
			suffix++
		}
		existing[prof.ID] = true
		cfg.Profiles = append(cfg.Profiles, prof)
		added = append(added, prof)
	}
	if len(added) == 0 {
		return nil, fmt.Errorf("không tìm thấy mẫu công việc phù hợp")
	}
	cfg.ActiveProfileID = added[len(added)-1].ID
	if err := Validate(cfg); err != nil {
		return nil, err
	}
	return added, nil
}
