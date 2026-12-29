package telemetry

import (
	"context"
	"math"
	"runtime"
	"slices"
	"sync"
	"time"

	"deckhop/internal/actions"
)

// PomodoroState represents the live state of the built-in focus timer.
type PomodoroState struct {
	Phase        string `json:"phase"`        // "work" or "break"
	Running      bool   `json:"running"`      // currently ticking
	RemainingSec int    `json:"remainingSec"` // seconds left in current phase
	TotalSec     int    `json:"totalSec"`     // total seconds of current phase
	Sessions     int    `json:"sessions"`     // completed work sessions
}

// GPUState reports GPU utilization and (when available) temperature and VRAM.
type GPUState struct {
	OK          bool    `json:"ok"`
	Name        string  `json:"name,omitempty"`
	Usage       float64 `json:"usage"`
	TempC       int     `json:"tempC,omitempty"`
	TempOK      bool    `json:"tempOk,omitempty"`
	VRAMUsedGB  float64 `json:"vramUsedGb,omitempty"`
	VRAMTotalGB float64 `json:"vramTotalGb,omitempty"`
}

// ExtraSnapshot carries optional Ver 2 live telemetry (OBS, Home Assistant, Active App, Per-App Audio, Brightness).
type ExtraSnapshot struct {
	ActiveApp    string `json:"activeApp,omitempty"`
	AudioDevice  string `json:"audioDevice,omitempty"`
	Brightness   int    `json:"brightness,omitempty"`
	BrightnessOK bool   `json:"brightnessOk,omitempty"`
	OBS          any    `json:"obs,omitempty"`
	HAOK         bool   `json:"haOk,omitempty"`
	HAStates     any    `json:"haStates,omitempty"`
	AudioApps    any    `json:"audioApps,omitempty"`
	ToggleStates any    `json:"toggleStates,omitempty"`
}

// Snapshot is pushed to connected phones in real time over WebSocket.
type Snapshot struct {
	Timestamp   int64              `json:"ts"`
	CPU         float64            `json:"cpu"`
	CPUOK       bool               `json:"cpuOk"`
	CPUCores    int                `json:"cpuCores"`
	RAMPercent  float64            `json:"ramPercent"`
	RAMUsedGB   float64            `json:"ramUsedGb"`
	RAMTotalGB  float64            `json:"ramTotalGb"`
	GPU         GPUState           `json:"gpu"`
	DiskOK      bool               `json:"diskOk"`
	DiskPercent float64            `json:"diskPercent"`
	DiskUsedGB  float64            `json:"diskUsedGb"`
	DiskFreeGB  float64            `json:"diskFreeGb"`
	DiskTotalGB float64            `json:"diskTotalGb"`
	NetOK       bool               `json:"netOk"`
	NetDownBps  float64            `json:"netDownBps"`
	NetUpBps    float64            `json:"netUpBps"`
	UptimeSec   uint64             `json:"uptimeSec"`
	Weather     WeatherState       `json:"weather"`
	MicMuted    bool               `json:"micMuted"`
	MicOK       bool               `json:"micOk"`
	Volume      int                `json:"volume"`
	AudioMuted  bool               `json:"audioMuted"`
	AudioOK     bool               `json:"audioOk"`
	Media       actions.NowPlaying `json:"media"`
	Pomodoro    PomodoroState      `json:"pomodoro"`
	// Ver 2 live telemetry fields
	ActiveApp    string `json:"activeApp,omitempty"`
	AudioDevice  string `json:"audioDevice,omitempty"`
	Brightness   int    `json:"brightness,omitempty"`
	BrightnessOK bool   `json:"brightnessOk,omitempty"`
	OBS          any    `json:"obs,omitempty"`
	HAOK         bool   `json:"haOk,omitempty"`
	HAStates     any    `json:"haStates,omitempty"`
	AudioApps    any    `json:"audioApps,omitempty"`
	ToggleStates any    `json:"toggleStates,omitempty"`
}

// Service samples system metrics, weather, audio/mic state, now playing, and manages Pomodoro.
type Service struct {
	platform actions.Platform
	sampler  hostSampler
	weather  *weatherFetcher

	mu            sync.Mutex
	workSec       int
	breakSec      int
	pomo          PomodoroState
	pomoLastAt    time.Time
	latest        Snapshot
	extraProvider func() ExtraSnapshot
	subscribers   []func(Snapshot)
}

func (s *Service) SetExtraProvider(fn func() ExtraSnapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.extraProvider = fn
}

func New(platform actions.Platform, workMin, breakMin int) *Service {
	if workMin < 1 {
		workMin = 25
	}
	if breakMin < 1 {
		breakMin = 5
	}
	wSec := workMin * 60
	return &Service{
		platform: platform,
		weather:  newWeatherFetcher("Hà Nội", 21.0285, 105.8542, "C"),
		workSec:  wSec,
		breakSec: breakMin * 60,
		pomo: PomodoroState{
			Phase:        "work",
			Running:      false,
			RemainingSec: wSec,
			TotalSec:     wSec,
		},
	}
}

func (s *Service) SetWeatherLocation(city string, lat, lon float64, unit string) {
	s.weather.configure(city, lat, lon, unit)
	s.weather.maybeRefresh(true, s.RefreshNow)
}

func (s *Service) RefreshWeatherNow() {
	s.weather.maybeRefresh(true, s.RefreshNow)
}

func (s *Service) SetPomodoroDurations(workMin, breakMin int) {
	if workMin < 1 {
		workMin = 25
	}
	if breakMin < 1 {
		breakMin = 5
	}
	s.mu.Lock()
	s.workSec = workMin * 60
	s.breakSec = breakMin * 60
	if !s.pomo.Running {
		if s.pomo.Phase == "work" {
			s.pomo.TotalSec = s.workSec
			s.pomo.RemainingSec = s.workSec
		} else {
			s.pomo.TotalSec = s.breakSec
			s.pomo.RemainingSec = s.breakSec
		}
	}
	s.mu.Unlock()
	s.RefreshNow()
}

func (s *Service) Subscribe(fn func(Snapshot)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subscribers = append(s.subscribers, fn)
}

func (s *Service) Latest() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.latest
}

// HandlePomodoro processes toggle, reset, and skip actions from tiles or PC Studio.
func (s *Service) HandlePomodoro(mode string) actions.Result {
	s.mu.Lock()
	now := time.Now()
	s.advancePomodoroLocked(now)
	switch mode {
	case "reset":
		s.pomo.Running = false
		if s.pomo.Phase == "work" {
			s.pomo.TotalSec = s.workSec
			s.pomo.RemainingSec = s.workSec
		} else {
			s.pomo.TotalSec = s.breakSec
			s.pomo.RemainingSec = s.breakSec
		}
	case "skip":
		s.pomo.Running = false
		if s.pomo.Phase == "work" {
			s.pomo.Phase = "break"
			s.pomo.TotalSec = s.breakSec
			s.pomo.RemainingSec = s.breakSec
		} else {
			s.pomo.Phase = "work"
			s.pomo.TotalSec = s.workSec
			s.pomo.RemainingSec = s.workSec
		}
	default: // toggle
		if s.pomo.Running {
			s.pomo.Running = false
		} else {
			if s.pomo.RemainingSec <= 0 {
				s.pomo.RemainingSec = s.pomo.TotalSec
			}
			s.pomo.Running = true
			s.pomoLastAt = now
		}
	}
	s.mu.Unlock()
	s.RefreshNow()
	return actions.Result{OK: true}
}

func (s *Service) advancePomodoroLocked(now time.Time) {
	if !s.pomo.Running {
		return
	}
	elapsed := int(now.Sub(s.pomoLastAt).Seconds())
	if elapsed <= 0 {
		return
	}
	s.pomoLastAt = s.pomoLastAt.Add(time.Duration(elapsed) * time.Second)
	s.pomo.RemainingSec -= elapsed
	if s.pomo.RemainingSec <= 0 {
		s.pomo.Running = false
		if s.pomo.Phase == "work" {
			s.pomo.Sessions++
			s.pomo.Phase = "break"
			s.pomo.TotalSec = s.breakSec
			s.pomo.RemainingSec = s.breakSec
		} else {
			s.pomo.Phase = "work"
			s.pomo.TotalSec = s.workSec
			s.pomo.RemainingSec = s.workSec
		}
	}
}

// Run starts periodic 1-second telemetry sampling until ctx is cancelled.
func (s *Service) Run(ctx context.Context) {
	s.weather.maybeRefresh(true, s.RefreshNow)
	s.RefreshNow()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.weather.maybeRefresh(false, nil)
			s.RefreshNow()
		}
	}
}

// RefreshNow immediately collects a fresh snapshot and broadcasts it to subscribers.
func (s *Service) RefreshNow() {
	now := time.Now()
	m := s.sampler.sample()
	var micMuted, micOK bool
	var audio actions.MediaStatus
	var audioOK bool
	var media actions.NowPlaying
	if s.platform != nil {
		micMuted, micOK = s.platform.ReadMic()
		audio, audioOK = s.platform.ReadAudio()
		media = s.platform.ReadNowPlaying()
	}

	const gb = 1024.0 * 1024.0 * 1024.0
	round1 := func(v float64) float64 { return math.Round(v*10) / 10 }

	s.mu.Lock()
	extraFn := s.extraProvider
	s.mu.Unlock()
	var extra ExtraSnapshot
	if extraFn != nil {
		extra = extraFn()
	}

	s.mu.Lock()
	s.advancePomodoroLocked(now)
	snap := Snapshot{
		Timestamp:    now.UnixMilli(),
		CPU:          m.CPU,
		CPUOK:        m.CPUOK,
		CPUCores:     runtime.NumCPU(),
		RAMPercent:   m.RAMPercent,
		RAMUsedGB:    round1(float64(m.RAMUsed) / gb),
		RAMTotalGB:   round1(float64(m.RAMTotal) / gb),
		GPU:          m.GPU,
		DiskOK:       m.DiskOK,
		DiskPercent:  m.DiskPercent,
		DiskUsedGB:   round1(float64(m.DiskUsed) / gb),
		DiskFreeGB:   round1(float64(m.DiskFree) / gb),
		DiskTotalGB:  round1(float64(m.DiskTotal) / gb),
		NetOK:        m.NetOK,
		NetDownBps:   m.NetDownBps,
		NetUpBps:     m.NetUpBps,
		UptimeSec:    m.UptimeSec,
		Weather:      s.weather.current(),
		MicMuted:     micMuted,
		MicOK:        micOK,
		Volume:       audio.Volume,
		AudioMuted:   audio.Muted,
		AudioOK:      audioOK,
		Media:        media,
		Pomodoro:     s.pomo,
		ActiveApp:    extra.ActiveApp,
		AudioDevice:  extra.AudioDevice,
		Brightness:   extra.Brightness,
		BrightnessOK: extra.BrightnessOK,
		OBS:          extra.OBS,
		HAOK:         extra.HAOK,
		HAStates:     extra.HAStates,
		AudioApps:    extra.AudioApps,
		ToggleStates: extra.ToggleStates,
	}
	s.latest = snap
	subs := slices.Clone(s.subscribers)
	s.mu.Unlock()

	for _, fn := range subs {
		fn(snap)
	}
}
