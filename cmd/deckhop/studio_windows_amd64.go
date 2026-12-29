//go:build windows

package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"github.com/lxn/walk"
	wv "github.com/wailsapp/go-webview2/pkg/edge"
	loader "github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"

	"deckhop/internal/aiquick"
	"deckhop/internal/audio"
	"deckhop/internal/config"
	"deckhop/internal/deck"
	"deckhop/internal/server"
	"deckhop/internal/soundboard"
	"deckhop/internal/telemetry"
	"deckhop/internal/updater"
	"deckhop/internal/watcher"
)

//go:embed studio/index.html studio/studio.css studio/studio.js
var studioAssets embed.FS

func randomNonce() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func buildStudioHTML(nonce, lang string) string {
	read := func(name string) string {
		data, _ := studioAssets.ReadFile("studio/" + name)
		return string(data)
	}
	if lang != "en" {
		lang = "vi"
	}
	return strings.NewReplacer(
		"__LANG__", lang,
		"__NONCE__", nonce,
		"__CSS__", server.FontsCSSInline()+"\n"+read("studio.css")+"\n"+server.BoardCSS(),
		"__ICONS_JS__", server.IconsJS()+"\n"+server.BoardJS(),
		"__JS__", read("studio.js"),
	).Replace(read("index.html"))
}

// studioHandler implements the 4-slot COM IUnknown + Invoke callback ABI for WebView2 events.
type studioHandler struct {
	table *[4]uintptr
	owner *studioView
}

func studioCallback(s *studioView, fn any) *studioHandler {
	return &studioHandler{
		table: &[4]uintptr{
			windows.NewCallback(func(_, _, _ uintptr) uintptr { return 0x80004002 }), // QueryInterface
			windows.NewCallback(func(_ uintptr) uintptr { return 1 }),                // AddRef
			windows.NewCallback(func(_ uintptr) uintptr { return 1 }),                // Release
			windows.NewCallback(fn),                                                  // Invoke
		},
		owner: s,
	}
}

func studioMethod(ptr unsafe.Pointer, slot int) wv.ComProc {
	table := *(*unsafe.Pointer)(ptr)
	return *(*wv.ComProc)(unsafe.Add(table, uintptr(slot)*unsafe.Sizeof(uintptr(0))))
}

type studioView struct {
	owner                                 *desktopApp
	host, placeholder                     *walk.Composite
	notice                                *walk.TextLabel
	controller                            *wv.ICoreWebView2Controller
	browser                               *wv.ICoreWebView2
	created, navigation, messages, failed *studioHandler
	nonce                                 string
	ready, closed, firstNavigation        bool
	loadTimeout                           *time.Timer
}

type studioRequest struct {
	Nonce      string           `json:"nonce"`
	Action     string           `json:"action"`
	Value      string           `json:"value,omitempty"`
	Values     []string         `json:"values,omitempty"`
	Key        string           `json:"key,omitempty"`
	Name       string           `json:"name,omitempty"`
	Num        int              `json:"num,omitempty"`
	TileID     string           `json:"tileId,omitempty"`
	ID         uint64           `json:"id,omitempty"`
	Deck       *deck.Config     `json:"deck,omitempty"`
	TileAction *deck.ActionSpec `json:"tileAction,omitempty"`
	Settings   *config.Settings `json:"settings,omitempty"`
}

func (s *studioView) start(app *desktopApp) {
	s.owner = app
	s.nonce = randomNonce()
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		s.unavailable("Không tìm thấy thư mục cache WebView2.")
		return
	}
	s.host.SizeChanged().Attach(s.resize)
	s.loadTimeout = time.AfterFunc(12*time.Second, func() {
		app.onUI(func() {
			if !s.ready && !s.closed {
				s.unavailable("Không khởi tạo được Microsoft Edge WebView2 Runtime. Hãy cài WebView2 Runtime rồi mở lại DeckHop.")
			}
		})
	})
	log.Printf("Starting WebView2 environment in %s", filepath.Join(cacheDir, "DeckHop", "WebView2"))
	if err := loader.CreateCoreWebView2EnvironmentWithOptions(s, loader.WithUserDataFolder(filepath.Join(cacheDir, "DeckHop", "WebView2"))); err != nil {
		log.Printf("CreateCoreWebView2EnvironmentWithOptions failed: %v", err)
		s.unavailable("Thiếu Microsoft Edge WebView2 Runtime trên máy tính: " + err.Error())
	}
}

func (s *studioView) unavailable(msg string) {
	log.Printf("Studio unavailable: %s", msg)
	if s.host != nil {
		s.host.SetVisible(false)
	}
	if s.placeholder != nil {
		s.placeholder.SetVisible(true)
	}
	if s.notice != nil {
		_ = s.notice.SetText(msg)
		s.notice.SetVisible(true)
	}
}

func (s *studioView) EnvironmentCompleted(code loader.HRESULT, raw *loader.ICoreWebView2Environment) loader.HRESULT {
	log.Printf("WebView2 EnvironmentCompleted: hr=0x%x raw=%v", uint32(code), raw != nil)
	if s.closed {
		return 0
	}
	if code < 0 || raw == nil {
		s.owner.onUI(func() { s.unavailable("Không thể mở môi trường WebView2.") })
		return 0
	}
	s.created = studioCallback(s, studioControllerReady)
	hr, _, _ := studioMethod(unsafe.Pointer(raw), 3).Call(
		uintptr(unsafe.Pointer(raw)),
		uintptr(s.host.Handle()),
		uintptr(unsafe.Pointer(s.created)),
	)
	log.Printf("CreateCoreWebView2Controller returned hr=0x%x", uint32(hr))
	if hr != 0 {
		s.owner.onUI(func() { s.unavailable("Không thể tạo WebView2 controller.") })
	}
	return 0
}

func studioControllerReady(h *studioHandler, code uintptr, c *wv.ICoreWebView2Controller) uintptr {
	s := h.owner
	log.Printf("WebView2 ControllerReady: hr=0x%x ctrl=%v", uint32(code), c != nil)
	if s.closed || code != 0 || c == nil {
		return 0
	}
	c.AddRef()
	s.controller = c
	_ = c.PutIsVisible(false)
	b, err := c.GetCoreWebView2()
	if err != nil || b == nil {
		log.Printf("GetCoreWebView2 failed: %v", err)
		return 0
	}
	s.browser = b
	if settings, err := b.GetSettings(); err == nil && settings != nil {
		_ = settings.PutAreHostObjectsAllowed(false)
		_ = settings.PutAreDefaultContextMenusEnabled(false)
		_ = settings.PutAreDevToolsEnabled(false)
		_ = settings.PutAreBrowserAcceleratorKeysEnabled(false)
		settings.Release()
	}

	s.navigation = studioCallback(s, studioNavigation)
	s.messages = studioCallback(s, studioMessage)
	s.failed = studioCallback(s, studioFailed)
	const (
		addNavigationStarting = 7
		addProcessFailed      = 25
		addWebMessageReceived = 34
	)
	for slot, handler := range map[int]*studioHandler{
		addNavigationStarting: s.navigation,
		addWebMessageReceived: s.messages,
		addProcessFailed:      s.failed,
	} {
		var cookie int64
		_, _, _ = studioMethod(unsafe.Pointer(b), slot).Call(
			uintptr(unsafe.Pointer(b)),
			uintptr(unsafe.Pointer(handler)),
			uintptr(unsafe.Pointer(&cookie)),
		)
	}

	s.firstNavigation = true
	cfg := s.owner.cfgStore.Get()
	err = b.NavigateToString(buildStudioHTML(s.nonce, cfg.Language))
	log.Printf("NavigateToString err=%v", err)
	return 0
}

func studioNavigation(h *studioHandler, _ uintptr, args unsafe.Pointer) uintptr {
	if h.owner.firstNavigation {
		h.owner.firstNavigation = false
		return 0
	}
	// Cancel any external navigation or file drop redirect.
	_, _, _ = studioMethod(args, 8).Call(uintptr(args), 1)
	return 0
}

func studioFailed(h *studioHandler, _, _ uintptr) uintptr {
	s := h.owner
	s.owner.onUI(func() {
		if !s.closed {
			s.unavailable("WebView2 gặp sự cố, hãy mở lại Bấm Đỡ.")
		}
	})
	return 0
}

func studioMessage(h *studioHandler, _ *wv.ICoreWebView2, args *wv.ICoreWebView2WebMessageReceivedEventArgs) uintptr {
	s := h.owner
	source, err := args.GetSource()
	if s.closed || err != nil || source != "about:blank" {
		return 0
	}
	text, err := args.TryGetWebMessageAsString()
	if err != nil || len(text) > 36<<20 {
		return 0
	}
	var req studioRequest
	if json.Unmarshal([]byte(text), &req) != nil || req.Nonce != s.nonce {
		return 0
	}
	s.owner.onUI(func() {
		if !s.closed {
			s.handleAction(req)
		}
	})
	return 0
}

func (s *studioView) resize() {
	if s.controller == nil || s.host == nil {
		return
	}
	bounds := s.host.ClientBoundsPixels()
	if (bounds.Width <= 0 || bounds.Height <= 0) && s.owner != nil && s.owner.window != nil {
		bounds = s.owner.window.ClientBoundsPixels()
	}
	if bounds.Width <= 0 || bounds.Height <= 0 {
		return
	}
	_ = s.controller.PutBounds(wv.Rect{Right: int32(bounds.Width), Bottom: int32(bounds.Height)})
}

func (s *studioView) postJSON(payload any) {
	if !s.ready || s.closed || s.browser == nil {
		return
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	_ = s.browser.PostWebMessageAsString(string(raw))
}

func (s *studioView) pushState() {
	s.owner.onUI(func() {
		if !s.ready || s.closed {
			return
		}
		s.postJSON(s.owner.snapshotForStudio())
	})
}

func (s *studioView) pushTelemetry(snap telemetry.Snapshot) {
	s.owner.onUI(func() {
		if !s.ready || s.closed {
			return
		}
		s.postJSON(map[string]any{"type": "telemetry", "telemetry": snap})
	})
}

func (s *studioView) toast(msg string) {
	s.owner.onUI(func() {
		s.postJSON(map[string]any{"type": "toast", "message": msg})
	})
}

func (s *studioView) tr(vi, en string) string {
	if s.owner != nil && s.owner.cfgStore != nil && s.owner.cfgStore.Get().Language == "en" {
		return en
	}
	return vi
}

func (s *studioView) handleAction(req studioRequest) {
	app := s.owner
	switch req.Action {
	case "js_error":
		log.Printf("Studio JS error: %s", req.Value)

	case "ready":
		log.Printf("Studio WebView2 UI ready!")
		s.ready = true
		if s.loadTimeout != nil {
			s.loadTimeout.Stop()
		}
		if s.placeholder != nil {
			s.placeholder.SetVisible(false)
		}
		if s.host != nil {
			s.host.SetVisible(true)
		}
		s.resize()
		if s.controller != nil {
			_ = s.controller.PutIsVisible(true)
		}
		s.postJSON(app.snapshotForStudio())

	case "save_deck":
		if req.Deck == nil {
			return
		}
		if _, err := app.deckStore.Save(*req.Deck); err != nil {
			s.toast(s.tr("Lỗi lưu Deck: ", "Failed to save Deck: ") + err.Error())
			return
		}
		s.toast(s.tr("Đã lưu & đồng bộ sang điện thoại", "Saved & synced to phone"))

	case "import_deck":
		if _, err := app.deckStore.ImportJSON([]byte(req.Value)); err != nil {
			s.toast(s.tr("Import thất bại: ", "Import failed: ") + err.Error())
			return
		}
		s.toast(s.tr("Đã nhập cấu hình Deck thành công", "Deck imported successfully"))
		s.postJSON(app.snapshotForStudio())

	case "reset_deck":
		if _, err := app.deckStore.ResetDefault(); err != nil {
			s.toast(s.tr("Không thể khôi phục mặc định", "Failed to reset defaults"))
			return
		}
		s.toast(s.tr("Đã khôi phục bộ Deck mặc định", "Restored default Deck"))
		s.postJSON(app.snapshotForStudio())

	case "install_templates":
		ids := req.Values
		if len(ids) == 0 && strings.TrimSpace(req.Value) != "" {
			ids = []string{req.Value}
		}
		cfg := app.deckStore.Get()
		added, err := deck.InstallTemplates(&cfg, ids)
		if err != nil {
			s.toast(s.tr("Không thể thêm mẫu: ", "Failed to install template: ") + err.Error())
			return
		}
		if _, err := app.deckStore.Save(cfg); err != nil {
			s.toast(s.tr("Lỗi lưu mẫu Profile: ", "Failed to save template profile: ") + err.Error())
			return
		}
		if len(added) == 1 {
			s.toast(fmt.Sprintf(s.tr("Đã thêm Profile \"%s\"", "Added profile \"%s\""), added[0].Name))
		} else {
			s.toast(fmt.Sprintf(s.tr("Đã thêm %d Profile công việc", "Added %d workflow profiles"), len(added)))
		}
		s.postJSON(app.snapshotForStudio())

	case "test_action":
		if req.TileAction == nil {
			return
		}
		act := *req.TileAction
		go func() {
			res := app.runner.Execute(context.Background(), act)
			if res.OK {
				s.toast(s.tr("Chạy thử thành công", "Test succeeded") + suffixMsg(res.Message))
			} else {
				s.toast(s.tr("Lỗi: ", "Error: ") + res.Message)
			}
		}()

	case "upload_icon":
		data, err := base64.StdEncoding.DecodeString(req.Value)
		if err != nil {
			s.toast(s.tr("Ảnh không hợp lệ", "Invalid image"))
			return
		}
		id, err := app.iconStore.Save(data, req.Key)
		if err != nil {
			s.toast(s.tr("Không lưu được ảnh: ", "Failed to save image: ") + err.Error())
			return
		}
		dataURL := ""
		if raw, ct, err := app.iconStore.Read(id); err == nil {
			dataURL = "data:" + ct + ";base64," + base64.StdEncoding.EncodeToString(raw)
		}
		s.postJSON(map[string]any{
			"type":     "icon_saved",
			"tileId":   req.TileID,
			"iconId":   id,
			"iconType": "custom",
			"dataUrl":  dataURL,
		})

	case "load_icon":
		if req.Value == "" || app.iconStore == nil {
			return
		}
		if raw, ct, err := app.iconStore.Read(req.Value); err == nil {
			s.postJSON(map[string]any{
				"type":    "icon_data",
				"iconId":  req.Value,
				"dataUrl": "data:" + ct + ";base64," + base64.StdEncoding.EncodeToString(raw),
			})
		}

	case "load_pack_icon":
		packID, fileName, ok := strings.Cut(req.Value, "/")
		if !ok || app.iconStore == nil {
			return
		}
		if raw, ct, err := app.iconStore.ReadPackIcon(packID, fileName); err == nil {
			s.postJSON(map[string]any{
				"type":    "pack_icon_data",
				"key":     req.Value,
				"dataUrl": "data:" + ct + ";base64," + base64.StdEncoding.EncodeToString(raw),
			})
		}

	case "import_pack":
		data, err := base64.StdEncoding.DecodeString(req.Value)
		if err != nil {
			s.toast(s.tr("File gói icon không hợp lệ", "Invalid icon pack file"))
			return
		}
		go func(name string, raw []byte) {
			pack, err := app.iconStore.ImportPack(name, raw)
			if err != nil {
				s.toast(s.tr("Import gói icon thất bại: ", "Icon pack import failed: ") + err.Error())
				return
			}
			app.onUI(func() {
				s.toast(fmt.Sprintf(s.tr("Đã nhập gói \"%s\" (%d icon)", "Imported pack \"%s\" (%d icons)"), pack.Name, pack.Count))
				s.postJSON(app.snapshotForStudio())
			})
		}(req.Name, data)

	case "delete_pack":
		if err := app.iconStore.DeletePack(req.Value); err != nil {
			s.toast(s.tr("Không xóa được gói icon", "Failed to delete icon pack"))
			return
		}
		s.toast(s.tr("Đã xóa gói icon", "Icon pack deleted"))
		s.postJSON(app.snapshotForStudio())

	case "upload_sound":
		data, err := base64.StdEncoding.DecodeString(req.Value)
		if err != nil {
			s.toast(s.tr("File âm thanh không hợp lệ", "Invalid audio file"))
			return
		}
		clip, err := app.soundStore.Save(req.Name, data, req.Key)
		if err != nil {
			s.toast(s.tr("Không lưu được âm thanh: ", "Failed to save sound: ") + err.Error())
			return
		}
		s.postJSON(map[string]any{
			"type":   "sound_saved",
			"tileId": req.TileID,
			"clip":   clip,
			"clips":  app.soundStore.List(),
		})
		s.toast(fmt.Sprintf(s.tr("Đã thêm clip \"%s\"", "Added clip \"%s\""), clip.Name))

	case "delete_sound":
		if err := app.soundStore.Delete(req.Value); err != nil {
			s.toast(s.tr("Không xóa được âm thanh", "Failed to delete sound"))
			return
		}
		s.toast(s.tr("Đã xóa clip âm thanh", "Sound clip deleted"))
		s.postJSON(app.snapshotForStudio())

	case "play_sound":
		go func(id string, vol int) {
			if err := app.soundStore.Play(id, vol); err != nil {
				s.toast(s.tr("Không phát được âm thanh: ", "Playback failed: ") + err.Error())
			}
		}(req.Value, req.Num)

	case "stop_sounds":
		soundboard.StopAll()
		s.toast(s.tr("Đã dừng toàn bộ Soundboard", "Stopped all soundboard audio"))

	case "slider_test":
		go func(kind, target string, val int) {
			_, _ = app.handleSlider(context.Background(), kind, target, val)
		}(req.Key, req.Value, req.Num)

	case "refresh_pc_lists":
		s.postJSON(map[string]any{
			"type":         "pc_lists",
			"audioApps":    audio.ListSessions(),
			"audioDevices": audio.ListOutputDevices(),
			"runningApps":  watcher.RunningWindowApps(),
			"soundClips":   app.soundStore.List(),
			"iconPacks":    app.iconStore.ListPacks(),
		})

	case "check_update":
		repo := strings.TrimSpace(req.Value)
		if repo == "" {
			repo = app.cfgStore.Get().UpdateRepo
		}
		go func(r string) {
			info := updater.CheckGitHub(context.Background(), r, config.AppVersion)
			app.onUI(func() {
				s.postJSON(map[string]any{"type": "update_result", "info": info})
				s.toast(info.Message)
			})
		}(repo)

	case "fetch_favicon":
		urlStr := req.Value
		tileID := req.TileID
		go func() {
			id, err := app.iconStore.FetchFavicon(urlStr)
			if err != nil {
				s.toast(s.tr("Không tải được favicon từ trang web", "Failed to fetch website favicon"))
				return
			}
			dataURL := ""
			if raw, ct, err := app.iconStore.Read(id); err == nil {
				dataURL = "data:" + ct + ";base64," + base64.StdEncoding.EncodeToString(raw)
			}
			app.onUI(func() {
				s.postJSON(map[string]any{
					"type":     "icon_saved",
					"tileId":   tileID,
					"iconId":   id,
					"iconType": "favicon",
					"dataUrl":  dataURL,
				})
				s.toast(s.tr("Đã lấy favicon thành công", "Favicon fetched"))
			})
		}()

	case "new_pair":
		app.createPairing(req.Value)
		s.postJSON(app.snapshotForStudio())

	case "select_network":
		if err := app.switchNetwork(req.Value); err != nil {
			s.toast(s.tr("Không chuyển được mạng: ", "Failed to switch network: ") + err.Error())
			return
		}
		s.postJSON(app.snapshotForStudio())

	case "revoke_device":
		if srv := app.currentServer(); srv != nil {
			srv.RevokeDevice(req.ID, req.Key)
		}
		s.postJSON(app.snapshotForStudio())

	case "revoke_all":
		if srv := app.currentServer(); srv != nil {
			srv.RevokeAll()
		}
		s.postJSON(app.snapshotForStudio())

	case "set_device_access":
		if srv := app.currentServer(); srv != nil {
			srv.SetDeviceAccess(req.ID, req.Key, req.Value)
		}
		s.postJSON(app.snapshotForStudio())

	case "rename_device":
		if srv := app.currentServer(); srv != nil {
			srv.RenameDevice(req.ID, req.Key, req.Value)
		}
		s.postJSON(app.snapshotForStudio())

	case "set_device_profile":
		if srv := app.currentServer(); srv != nil {
			srv.SetDeviceProfile(req.ID, req.Key, req.Value)
		}
		s.toast(s.tr("Đã cập nhật Profile riêng cho thiết bị", "Updated device profile"))
		s.postJSON(app.snapshotForStudio())

	case "save_settings":
		if req.Settings == nil {
			return
		}
		prev := app.cfgStore.Get()
		next := *req.Settings
		if err := app.cfgStore.Save(next); err != nil {
			s.toast(s.tr("Không lưu được cài đặt: ", "Failed to save settings: ") + err.Error())
			return
		}
		_ = setStartWithWindows(next.StartWithWindows)
		app.tel.SetPomodoroDurations(next.PomodoroWorkMin, next.PomodoroBreakMin)
		app.tel.SetWeatherLocation(next.WeatherCity, next.WeatherLat, next.WeatherLon, next.WeatherUnit)
		app.obsClient.Configure(next.OBSEnabled, next.OBSURL, next.OBSPassword)
		app.haClient.Configure(next.HAEnabled, next.HAURL, next.HAToken)
		app.aiSvc.Configure(aiquick.Config{
			Provider: next.AIProvider,
			BaseURL:  next.AIBaseURL,
			Model:    next.AIModel,
			APIKey:   next.AIKey,
		})
		if srv := app.currentServer(); srv != nil {
			srv.BroadcastSettings(next)
		}
		if prev.Language != next.Language {
			app.rebuildTrayMenu()
		}
		if prev.Port != next.Port {
			_ = app.switchNetwork(app.activeNetName)
		}
		s.toast(s.tr("Đã lưu cài đặt", "Settings saved"))
		s.postJSON(app.snapshotForStudio())

	case "search_weather_city":
		query := req.Value
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
			defer cancel()
			results, err := telemetry.SearchLocations(ctx, query)
			if err != nil {
				s.toast(s.tr("Không tìm thấy địa điểm: ", "Location not found: ") + err.Error())
				return
			}
			app.onUI(func() {
				s.postJSON(map[string]any{"type": "weather_locations", "results": results})
			})
		}()

	case "board_pomodoro":
		app.tel.HandlePomodoro(req.Value)

	case "board_media":
		target := req.Value
		go func() {
			_ = app.runner.Execute(context.Background(), deck.ActionSpec{Kind: "media", Target: target})
		}()

	case "board_mic":
		go func() {
			_ = app.runner.Execute(context.Background(), deck.ActionSpec{Kind: "mic", Target: "toggle"})
		}()

	case "board_weather_refresh":
		app.tel.RefreshWeatherNow()
		s.toast(s.tr("Đang cập nhật thời tiết…", "Refreshing weather…"))

	case "detect_weather_location":
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			defer cancel()
			loc, err := telemetry.DetectLocationByIP(ctx)
			if err != nil {
				s.toast(s.tr("Không tự định vị được: ", "Auto-detect failed: ") + err.Error())
				return
			}
			app.onUI(func() {
				s.postJSON(map[string]any{"type": "weather_detected", "location": loc})
				s.toast(s.tr("Đã xác định vị trí: ", "Detected location: ") + loc.Name)
			})
		}()
	}
}

func suffixMsg(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	return " · " + s
}

func (s *studioView) close() {
	s.closed = true
	if s.loadTimeout != nil {
		s.loadTimeout.Stop()
	}
	if s.controller != nil {
		_, _, _ = studioMethod(unsafe.Pointer(s.controller), 24).Call(uintptr(unsafe.Pointer(s.controller)))
		if s.browser != nil {
			s.browser.Release()
		}
		s.controller.Release()
	}
}
