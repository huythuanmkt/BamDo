package actions

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"deckhop/internal/deck"
)

type fakePlatform struct {
	log     []string
	micMute bool
	vol     int
}

func (f *fakePlatform) SendHotkey(vks []uint16) error {
	f.log = append(f.log, "hotkey")
	return nil
}
func (f *fakePlatform) TypeText(text string, paste bool) error {
	f.log = append(f.log, "text:"+text)
	return nil
}
func (f *fakePlatform) ReadClipboard() (string, error) { return "", nil }
func (f *fakePlatform) LaunchApp(target, args, workDir string) error {
	f.log = append(f.log, "app:"+target)
	return nil
}
func (f *fakePlatform) OpenURL(rawURL string) error {
	f.log = append(f.log, "url:"+rawURL)
	return nil
}
func (f *fakePlatform) RunScript(_ context.Context, shell, script, _ string, _ bool) (string, error) {
	f.log = append(f.log, "script:"+shell)
	return "ok", nil
}
func (f *fakePlatform) MediaAction(target string, volume int) (MediaStatus, error) {
	f.log = append(f.log, "media:"+target)
	if target == "set_volume" {
		f.vol = volume
	}
	return MediaStatus{Volume: f.vol}, nil
}
func (f *fakePlatform) MicAction(mode string) (bool, bool) {
	if mode == "toggle" {
		f.micMute = !f.micMute
	} else if mode == "mute" {
		f.micMute = true
	} else if mode == "unmute" {
		f.micMute = false
	}
	f.log = append(f.log, "mic:"+mode)
	return f.micMute, true
}
func (f *fakePlatform) SystemAction(target string) error {
	f.log = append(f.log, "sys:"+target)
	return nil
}
func (f *fakePlatform) WindowAction(op, appName, mode string) (string, error) {
	f.log = append(f.log, "win:"+op+":"+appName+":"+mode)
	return "ok:" + op, nil
}
func (f *fakePlatform) ReadAudio() (MediaStatus, bool) { return MediaStatus{Volume: f.vol}, true }
func (f *fakePlatform) ReadMic() (bool, bool)          { return f.micMute, true }
func (f *fakePlatform) ReadNowPlaying() NowPlaying     { return NowPlaying{Title: "Song", Playback: "playing"} }

func TestParseCombo(t *testing.T) {
	vks, err := ParseCombo("Ctrl+Shift+F13")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []uint16{vkControl, vkShift, vkF1 + 12}
	if !slices.Equal(vks, want) {
		t.Fatalf("got %v, want %v", vks, want)
	}

	vks2, err := ParseCombo("Ctrl++")
	if err != nil || !slices.Equal(vks2, []uint16{vkControl, vkOemPlus}) {
		t.Fatalf("Ctrl++ parse failed: %v, %v", vks2, err)
	}

	if _, err := ParseCombo("Ctrl+NotAKey"); err == nil {
		t.Fatal("expected error for invalid key")
	}
}

func TestRunnerMacroWebhookAndExtension(t *testing.T) {
	fp := &fakePlatform{vol: 50}
	runner := NewRunner(fp)

	res := runner.Execute(context.Background(), deck.ActionSpec{
		Kind: "macro",
		Steps: []deck.MacroStep{
			{Action: deck.ActionSpec{Kind: "hotkey", Combo: "Ctrl+S"}},
			{DelayMs: 5, Action: deck.ActionSpec{Kind: "text", Text: "hello"}},
			{Action: deck.ActionSpec{Kind: "mic", Target: "toggle"}},
		},
	})
	if !res.OK {
		t.Fatalf("macro failed: %s", res.Message)
	}
	want := []string{"hotkey", "text:hello", "mic:toggle"}
	if !slices.Equal(fp.log, want) {
		t.Fatalf("got log %v, want %v", fp.log, want)
	}

	// Webhook test
	hit := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit = r.Method == http.MethodPost
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	wres := runner.Execute(context.Background(), deck.ActionSpec{
		Kind: "webhook", Target: srv.URL, Method: "POST", Body: `{"ping":true}`,
	})
	if !wres.OK || !hit {
		t.Fatalf("webhook failed: %+v, hit=%v", wres, hit)
	}

	// Custom plugin extension hook (Phase 2 readiness)
	runner.RegisterHandler("obs", func(_ context.Context, a deck.ActionSpec) Result {
		return Result{OK: true, Message: "scene:" + a.Target}
	})
	eres := runner.Execute(context.Background(), deck.ActionSpec{Kind: "obs", Target: "Main"})
	if !eres.OK || eres.Message != "scene:Main" {
		t.Fatalf("extension handler failed: %+v", eres)
	}

	// Window management actions (Minimize / Maximize / Close / Pin / Switch App / Snap / Tab / Desktop)
	for _, spec := range []deck.ActionSpec{
		{Kind: "minimize_app"},
		{Kind: "maximize_app", AppName: "chrome.exe", Target: "toggle"},
		{Kind: "close_app", AppName: "notepad.exe"},
		{Kind: "pin_window"},
		{Kind: "switch_app", Target: "focus", AppName: "Adobe Premiere Pro.exe"},
		{Kind: "switch_app", Target: "last"},
		{Kind: "snap_window", Target: "monitor_right"},
		{Kind: "switch_tab", Target: "reopen"},
		{Kind: "virtual_desktop", Target: "right"},
	} {
		r := runner.Execute(context.Background(), spec)
		if !r.OK {
			t.Fatalf("window action %s failed: %s", spec.Kind, r.Message)
		}
	}
	winLog := fp.log[len(fp.log)-9:]
	wantWin := []string{
		"win:minimize::",
		"win:maximize:chrome.exe:toggle",
		"win:close:notepad.exe:",
		"win:pin::",
		"win:focus:Adobe Premiere Pro.exe:",
		"hotkey",
		"hotkey",
		"hotkey",
		"hotkey",
	}
	if !slices.Equal(winLog, wantWin) {
		t.Fatalf("got window log %v, want %v", winLog, wantWin)
	}
}

func TestAllTemplateHotkeysParseCleanly(t *testing.T) {
	for _, meta := range deck.ListProfileTemplates() {
		prof, ok := deck.BuildProfileTemplate(meta.ID)
		if !ok {
			t.Fatalf("template %q missing builder", meta.ID)
		}
		for _, pg := range prof.Pages {
			for _, tile := range pg.Tiles {
				if tile.Action.Kind == "hotkey" {
					if _, err := ParseCombo(tile.Action.Combo); err != nil {
						t.Errorf("template %q tile %q invalid hotkey %q: %v", meta.ID, tile.ID, tile.Action.Combo, err)
					}
				}
			}
		}
	}
}
