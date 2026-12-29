package actions

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"deckhop/internal/deck"
)

// MediaStatus reports master audio output state after a media/volume command.
type MediaStatus struct {
	Volume int  `json:"volume"`
	Muted  bool `json:"muted"`
}

// NowPlaying reports the active system media track when available.
type NowPlaying struct {
	Title    string `json:"title,omitempty"`
	Artist   string `json:"artist,omitempty"`
	Playback string `json:"playback,omitempty"` // playing, paused, stopped
}

// Platform abstracts OS-level execution primitives (implemented natively on Windows).
type Platform interface {
	SendHotkey(vks []uint16) error
	TypeText(text string, paste bool) error
	ReadClipboard() (string, error)
	LaunchApp(target, args, workDir string) error
	OpenURL(rawURL string) error
	RunScript(ctx context.Context, shell, script, workDir string, hidden bool) (string, error)
	MediaAction(target string, volume int) (MediaStatus, error)
	MicAction(mode string) (muted bool, ok bool)
	SystemAction(target string) error
	WindowAction(op, appName, mode string) (string, error)
	ReadAudio() (MediaStatus, bool)
	ReadMic() (muted bool, ok bool)
	ReadNowPlaying() NowPlaying
}

// Result is returned after executing a tile action.
type Result struct {
	OK         bool   `json:"ok"`
	Message    string `json:"message,omitempty"`
	MicMuted   *bool  `json:"micMuted,omitempty"`
	Volume     *int   `json:"volume,omitempty"`
	AudioMuted *bool  `json:"audioMuted,omitempty"`
}

// HandlerFunc allows Phase 2 plugins (e.g., OBS WebSocket, Soundboard) to register custom action kinds.
type HandlerFunc func(ctx context.Context, action deck.ActionSpec) Result

// PomodoroHandler handles pomodoro actions wired from the telemetry service.
type PomodoroHandler func(mode string) Result

// Runner dispatches tile actions safely and notifies telemetry listeners of state changes.
type Runner struct {
	platform      Platform
	httpClient    *http.Client
	mu            sync.RWMutex
	handlers      map[string]HandlerFunc
	pomodoro      PomodoroHandler
	onStateChange func()
}

func NewRunner(platform Platform) *Runner {
	return &Runner{
		platform:   platform,
		httpClient: &http.Client{Timeout: 8 * time.Second},
		handlers:   make(map[string]HandlerFunc),
	}
}

func (r *Runner) SetOnStateChange(fn func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.onStateChange = fn
}

func (r *Runner) SetPomodoroHandler(fn PomodoroHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pomodoro = fn
}

// RegisterHandler attaches an extension handler for a custom action kind (e.g., "obs", "soundboard").
func (r *Runner) RegisterHandler(kind string, fn HandlerFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.handlers[kind] = fn
}

func (r *Runner) Platform() Platform { return r.platform }

func (r *Runner) notifyChange() {
	r.mu.RLock()
	fn := r.onStateChange
	r.mu.RUnlock()
	if fn != nil {
		go fn()
	}
}

// Execute runs an ActionSpec with context timeout protection.
func (r *Runner) Execute(ctx context.Context, action deck.ActionSpec) Result {
	if r.platform == nil {
		return Result{OK: false, Message: "platform unavailable"}
	}
	r.mu.RLock()
	ext := r.handlers[action.Kind]
	pomo := r.pomodoro
	r.mu.RUnlock()
	if ext != nil {
		res := ext(ctx, action)
		if res.OK {
			r.notifyChange()
		}
		return res
	}

	switch action.Kind {
	case "", "none", "folder", "back", "page", "profile":
		return Result{OK: true}

	case "hotkey":
		vks, err := ParseCombo(action.Combo)
		if err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		if err := r.platform.SendHotkey(vks); err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		return Result{OK: true, Message: action.Combo}

	case "macro":
		return r.runMacro(ctx, action.Steps)

	case "text":
		paste := action.Paste || strings.Contains(action.Text, "\n") || len([]rune(action.Text)) > 120
		if err := r.platform.TypeText(action.Text, paste); err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		return Result{OK: true}

	case "app":
		if err := r.platform.LaunchApp(action.Target, action.Args, action.WorkingDir); err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		return Result{OK: true}

	case "url":
		if err := r.platform.OpenURL(action.Target); err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		return Result{OK: true}

	case "script":
		runCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
		defer cancel()
		out, err := r.platform.RunScript(runCtx, action.Shell, action.Script, action.WorkingDir, action.Hidden)
		if err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		return Result{OK: true, Message: strings.TrimSpace(out)}

	case "media":
		st, err := r.platform.MediaAction(action.Target, action.Volume)
		if err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		r.notifyChange()
		vol, muted := st.Volume, st.Muted
		return Result{OK: true, Volume: &vol, AudioMuted: &muted}

	case "mic":
		mode := action.Target
		if mode == "" {
			mode = "toggle"
		}
		muted, ok := r.platform.MicAction(mode)
		if !ok {
			return Result{OK: false, Message: "no active microphone available"}
		}
		r.notifyChange()
		return Result{OK: true, MicMuted: &muted}

	case "system":
		if err := r.platform.SystemAction(action.Target); err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		return Result{OK: true}

	case "minimize_app":
		msg, err := r.platform.WindowAction("minimize", action.AppName, "")
		if err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		return Result{OK: true, Message: msg}

	case "maximize_app":
		mode := action.Target
		if mode == "" {
			mode = "toggle"
		}
		msg, err := r.platform.WindowAction("maximize", action.AppName, mode)
		if err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		return Result{OK: true, Message: msg}

	case "close_app":
		msg, err := r.platform.WindowAction("close", action.AppName, "")
		if err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		return Result{OK: true, Message: msg}

	case "pin_window":
		msg, err := r.platform.WindowAction("pin", action.AppName, "")
		if err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		return Result{OK: true, Message: msg}

	case "switch_app":
		if action.Target == "focus" || (action.Target == "" && strings.TrimSpace(action.AppName) != "") {
			msg, err := r.platform.WindowAction("focus", action.AppName, action.Args)
			if err != nil {
				return Result{OK: false, Message: err.Error()}
			}
			return Result{OK: true, Message: msg}
		}
		if err := r.platform.SendHotkey([]uint16{vkMenu, vkTab}); err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		return Result{OK: true}

	case "snap_window":
		var vks []uint16
		switch action.Target {
		case "", "left":
			vks = []uint16{vkLWin, vkLeft}
		case "right":
			vks = []uint16{vkLWin, vkRight}
		case "monitor_left":
			vks = []uint16{vkLWin, vkShift, vkLeft}
		case "monitor_right":
			vks = []uint16{vkLWin, vkShift, vkRight}
		default:
			return Result{OK: false, Message: fmt.Sprintf("unknown snap target %q", action.Target)}
		}
		if err := r.platform.SendHotkey(vks); err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		return Result{OK: true}

	case "switch_tab":
		var vks []uint16
		switch action.Target {
		case "", "next":
			vks = []uint16{vkControl, vkTab}
		case "prev":
			vks = []uint16{vkControl, vkShift, vkTab}
		case "new":
			vks = []uint16{vkControl, 'T'}
		case "close":
			vks = []uint16{vkControl, 'W'}
		case "reopen":
			vks = []uint16{vkControl, vkShift, 'T'}
		default:
			return Result{OK: false, Message: fmt.Sprintf("unknown switch_tab target %q", action.Target)}
		}
		if err := r.platform.SendHotkey(vks); err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		return Result{OK: true}

	case "virtual_desktop":
		var vks []uint16
		switch action.Target {
		case "left":
			vks = []uint16{vkControl, vkLWin, vkLeft}
		case "", "right":
			vks = []uint16{vkControl, vkLWin, vkRight}
		case "overview":
			vks = []uint16{vkLWin, vkTab}
		case "new":
			vks = []uint16{vkControl, vkLWin, 'D'}
		case "close":
			vks = []uint16{vkControl, vkLWin, vkF1 + 3} // Ctrl+Win+F4
		default:
			return Result{OK: false, Message: fmt.Sprintf("unknown virtual_desktop target %q", action.Target)}
		}
		if err := r.platform.SendHotkey(vks); err != nil {
			return Result{OK: false, Message: err.Error()}
		}
		return Result{OK: true}

	case "webhook":
		return r.runWebhook(ctx, action)

	case "pomodoro":
		if pomo == nil {
			return Result{OK: false, Message: "pomodoro unavailable"}
		}
		res := pomo(action.Target)
		if res.OK {
			r.notifyChange()
		}
		return res

	default:
		return Result{OK: false, Message: fmt.Sprintf("unsupported action kind %q", action.Kind)}
	}
}

func (r *Runner) runMacro(ctx context.Context, steps []deck.MacroStep) Result {
	if len(steps) == 0 {
		return Result{OK: false, Message: "macro has no steps"}
	}
	for i, step := range steps {
		if step.DelayMs > 0 {
			timer := time.NewTimer(time.Duration(step.DelayMs) * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return Result{OK: false, Message: "macro cancelled"}
			case <-timer.C:
			}
		}
		if step.Action.Kind == "macro" {
			return Result{OK: false, Message: "nested macro not allowed"}
		}
		res := r.Execute(ctx, step.Action)
		if !res.OK {
			return Result{OK: false, Message: fmt.Sprintf("step %d failed: %s", i+1, res.Message)}
		}
	}
	return Result{OK: true}
}

func (r *Runner) runWebhook(ctx context.Context, action deck.ActionSpec) Result {
	method := strings.ToUpper(strings.TrimSpace(action.Method))
	if method == "" {
		method = http.MethodPost
	}
	var body io.Reader
	if action.Body != "" {
		body = bytes.NewBufferString(action.Body)
	}
	req, err := http.NewRequestWithContext(ctx, method, action.Target, body)
	if err != nil {
		return Result{OK: false, Message: err.Error()}
	}
	hasContentType := false
	for k, v := range action.Headers {
		if strings.EqualFold(k, "content-type") {
			hasContentType = true
		}
		req.Header.Set(k, v)
	}
	if action.Body != "" && !hasContentType {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := r.httpClient.Do(req)
	if err != nil {
		return Result{OK: false, Message: err.Error()}
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode >= 400 {
		return Result{OK: false, Message: fmt.Sprintf("HTTP %d", resp.StatusCode)}
	}
	return Result{OK: true, Message: fmt.Sprintf("HTTP %d", resp.StatusCode)}
}

var ErrUnsupportedPlatform = errors.New("unsupported platform")
