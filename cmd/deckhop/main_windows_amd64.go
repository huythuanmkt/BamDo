//go:build windows

package main

//go:generate go tool rsrc -arch amd64 -manifest DeckHop.manifest -ico DeckHop.ico -o resources_windows_amd64.syso

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/lxn/walk"
	"github.com/lxn/walk/declarative"
	"github.com/lxn/win"
	"golang.org/x/sys/windows"

	"deckhop/internal/actions"
	"deckhop/internal/aiquick"
	"deckhop/internal/audio"
	"deckhop/internal/config"
	"deckhop/internal/deck"
	"deckhop/internal/icons"
	"deckhop/internal/localnet"
	"deckhop/internal/obs"
	"deckhop/internal/server"
	"deckhop/internal/smarthome"
	"deckhop/internal/soundboard"
	"deckhop/internal/telemetry"
	"deckhop/internal/watcher"
)

type desktopApp struct {
	dataDir    string
	hostName   string
	cfgStore   *config.Store
	deckStore  *deck.Store
	iconStore  *icons.Store
	soundStore *soundboard.Store
	remStore   *server.RememberedStore
	runner     *actions.Runner
	tel        *telemetry.Service
	obsClient  *obs.Client
	haClient   *smarthome.Client
	aiSvc      *aiquick.Service
	window     *walk.MainWindow
	tray       *walk.NotifyIcon
	studio     studioView

	mu             sync.Mutex
	srv            *server.Server
	stopAnnounce   context.CancelFunc
	networks       []localnet.Candidate
	activeNetName  string
	quitting       bool
	audioCacheAt   time.Time
	audioDevCache  string
	audioAppsCache []audio.AppSession
}

func main() {
	runtime.LockOSThread()
	background := flag.Bool("background", false, "Start minimized in the Windows system tray")
	headless := flag.Bool("headless", false, "Run server without GUI window (CLI mode)")
	flag.Parse()

	initLogger(*headless)
	defer func() {
		if r := recover(); r != nil {
			log.Printf("BamDo panic: %v", r)
			walk.MsgBox(nil, "Bấm Đỡ", fmt.Sprintf("Bấm Đỡ gặp lỗi không mong muốn: %v\nXem log tại %%APPDATA%%\\DeckHop\\deckhop.log", r), walk.MsgBoxOK|walk.MsgBoxIconError)
		}
	}()
	log.Printf("Bấm Đỡ starting (background=%v, headless=%v)", *background, *headless)

	if err := run(*background, *headless); err != nil {
		log.Printf("Bấm Đỡ fatal error: %v", err)
		if *headless {
			fmt.Fprintln(os.Stderr, "Bấm Đỡ:", err)
			os.Exit(1)
		}
		walk.MsgBox(nil, "Bấm Đỡ", err.Error(), walk.MsgBoxOK|walk.MsgBoxIconError)
	}
}

func initLogger(toConsole bool) {
	dir, err := config.DataDir()
	if err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, "deckhop.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return
	}
	if toConsole {
		log.SetOutput(io.MultiWriter(f, os.Stderr))
	} else {
		log.SetOutput(f)
	}
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
}

const (
	singleInstanceMutexName = `Local\DeckHopSingleInstance`
	reopenEventName         = `Local\DeckHopReopenEvent`
)

func run(background, headless bool) error {
	mutex, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(singleInstanceMutexName))
	if mutex != 0 {
		defer windows.CloseHandle(mutex)
	}
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) && !headless {
		if signalReopenRunningInstance() || bringExistingToFront() {
			log.Printf("Existing Bấm Đỡ window restored")
			return nil
		}
		walk.MsgBox(nil, "Bấm Đỡ", "Bấm Đỡ đang chạy ở khay hệ thống (System Tray).\nBấm Đỡ is already running in the system tray.", walk.MsgBoxOK|walk.MsgBoxIconInformation)
		return nil
	}

	var reopenEvent windows.Handle
	if !headless {
		if ev, evErr := windows.CreateEvent(nil, 0, 0, windows.StringToUTF16Ptr(reopenEventName)); evErr == nil {
			reopenEvent = ev
			defer windows.CloseHandle(reopenEvent)
		}
	}

	dataDir, err := config.DataDir()
	if err != nil {
		return err
	}
	cfgStore, err := config.Open(filepath.Join(dataDir, "config.json"))
	if err != nil {
		return err
	}
	deckStore, err := deck.Open(filepath.Join(dataDir, "deck.json"))
	if err != nil {
		return err
	}
	iconStore, err := icons.Open(filepath.Join(dataDir, "icons"))
	if err != nil {
		return err
	}
	soundStore, err := soundboard.Open(filepath.Join(dataDir, "sounds"))
	if err != nil {
		return err
	}
	remStore, err := server.OpenRemembered(filepath.Join(dataDir, "devices.json"))
	if err != nil {
		return err
	}

	hostName, _ := os.Hostname()
	if hostName == "" {
		hostName = "Bấm Đỡ PC"
	}

	cfg := cfgStore.Get()
	platform := actions.NewPlatform()
	runner := actions.NewRunner(platform)
	tel := telemetry.New(platform, cfg.PomodoroWorkMin, cfg.PomodoroBreakMin)
	tel.SetWeatherLocation(cfg.WeatherCity, cfg.WeatherLat, cfg.WeatherLon, cfg.WeatherUnit)
	runner.SetPomodoroHandler(tel.HandlePomodoro)
	runner.RegisterHandler("weather", func(_ context.Context, _ deck.ActionSpec) actions.Result {
		tel.RefreshWeatherNow()
		return actions.Result{OK: true, Message: "refreshing weather"}
	})
	runner.SetOnStateChange(tel.RefreshNow)

	obsClient := obs.New(tel.RefreshNow)
	obsClient.Configure(cfg.OBSEnabled, cfg.OBSURL, cfg.OBSPassword)

	haClient := smarthome.New(tel.RefreshNow)
	haClient.Configure(cfg.HAEnabled, cfg.HAURL, cfg.HAToken)

	aiSvc := aiquick.New(platform)
	aiSvc.Configure(aiquick.Config{
		Provider: cfg.AIProvider,
		BaseURL:  cfg.AIBaseURL,
		Model:    cfg.AIModel,
		APIKey:   cfg.AIKey,
	})

	app := &desktopApp{
		dataDir:    dataDir,
		hostName:   hostName,
		cfgStore:   cfgStore,
		deckStore:  deckStore,
		iconStore:  iconStore,
		soundStore: soundStore,
		remStore:   remStore,
		runner:     runner,
		tel:        tel,
		obsClient:  obsClient,
		haClient:   haClient,
		aiSvc:      aiSvc,
	}

	// Register Ver 2 action handlers (Per-App Audio, Output Switcher, Soundboard, OBS v5, Home Assistant, AI Quick)
	runner.RegisterHandler("app_audio", func(_ context.Context, act deck.ActionSpec) actions.Result {
		sess, err := audio.SetAppAudio(act.AppName, act.Target, act.Volume)
		if err != nil {
			return actions.Result{OK: false, Message: err.Error()}
		}
		app.invalidateAudioCache()
		return actions.Result{OK: true, Message: fmt.Sprintf("%s: %d%%", sess.Name, sess.Volume)}
	})
	runner.RegisterHandler("audio_device", func(_ context.Context, act deck.ActionSpec) actions.Result {
		dev, err := audio.SetOutputDevice(act.Target)
		if err != nil {
			return actions.Result{OK: false, Message: err.Error()}
		}
		app.invalidateAudioCache()
		return actions.Result{OK: true, Message: dev.Name}
	})
	runner.RegisterHandler("soundboard", func(_ context.Context, act deck.ActionSpec) actions.Result {
		if err := soundStore.Play(act.Target, act.Volume); err != nil {
			return actions.Result{OK: false, Message: err.Error()}
		}
		return actions.Result{OK: true}
	})
	runner.RegisterHandler("obs", obsClient.Execute)
	runner.RegisterHandler("ha", haClient.Execute)
	runner.RegisterHandler("ai_quick", aiSvc.Execute)

	tel.SetExtraProvider(app.collectExtraTelemetry)

	// Wire real-time sync from PC edits & telemetry to all connected phones + Studio UI + System Tray menu.
	deckStore.Subscribe(func(c deck.Config) {
		if srv := app.currentServer(); srv != nil {
			srv.BroadcastDeck(c)
		}
		app.onUI(app.rebuildTrayMenu)
	})

	lastStudioTick := time.Time{}
	tel.Subscribe(func(snap telemetry.Snapshot) {
		if srv := app.currentServer(); srv != nil {
			srv.BroadcastTelemetry(snap)
		}
		if !headless && time.Since(lastStudioTick) >= 1500*time.Millisecond {
			lastStudioTick = time.Now()
			app.studio.pushTelemetry(snap)
		}
	})

	if err := app.startBestNetwork(cfg.PreferredNetwork); err != nil {
		return err
	}
	defer app.stopServer()
	log.Printf("Server listening on %s (net=%s)", app.currentServer().Address(), app.activeNetName)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start Ver 2 background services (OBS v5, Home Assistant poller)
	go app.obsClient.Run(ctx)
	go app.haClient.Run(ctx)

	if headless {
		go tel.Run(ctx)
		pair := app.createPairing(server.AccessFull)
		if pair != nil {
			fmt.Printf("DeckHop listening at http://%s\n", pair.Address)
			fmt.Printf("6-digit pairing code: %s (expires %s)\n", pair.Digits, pair.Expires.Format("15:04:05"))
			fmt.Printf("Direct QR URL: %s\n", pair.URL)
		}
		sigCh, stopSig := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
		defer stopSig()
		<-sigCh.Done()
		return nil
	}

	return app.runWindow(ctx, background, reopenEvent)
}

func (a *desktopApp) runWindow(ctx context.Context, background bool, reopenEvent windows.Handle) error {
	var host *walk.Composite
	var placeholder *walk.Composite
	var notice *walk.TextLabel

	appIcon, iconErr := walk.NewIconFromResourceId(2)
	if iconErr != nil || appIcon == nil {
		appIcon = walk.IconApplication()
	} else {
		defer appIcon.Dispose()
	}

	loadingText := "Đang khởi tạo Bấm Đỡ Studio…"
	if a.cfgStore.Get().Language == "en" {
		loadingText = "Starting Bấm Đỡ Studio…"
	}
	canvasBrush := declarative.SolidColorBrush{Color: walk.RGB(12, 15, 22)}
	err := (declarative.MainWindow{
		AssignTo:   &a.window,
		Title:      "Bấm Đỡ — Stream Deck Studio",
		Icon:       appIcon,
		MinSize:    declarative.Size{Width: 960, Height: 600},
		Size:       declarative.Size{Width: 1260, Height: 760},
		Visible:    false,
		Background: canvasBrush,
		Layout:     declarative.VBox{MarginsZero: true, SpacingZero: true},
		Children: []declarative.Widget{
			declarative.Composite{
				AssignTo:      &host,
				Visible:       false,
				StretchFactor: 1,
				Background:    canvasBrush,
				Layout:        declarative.VBox{MarginsZero: true},
			},
			declarative.Composite{
				AssignTo:      &placeholder,
				StretchFactor: 1,
				Background:    canvasBrush,
				Layout:        declarative.VBox{Margins: declarative.Margins{Left: 24, Top: 24, Right: 24, Bottom: 24}},
				Children: []declarative.Widget{
					declarative.VSpacer{},
					declarative.TextLabel{
						AssignTo:      &notice,
						Text:          loadingText,
						TextAlignment: declarative.AlignHCenterVCenter,
						TextColor:     walk.RGB(241, 245, 249),
						Font:          declarative.Font{Family: "Segoe UI", PointSize: 11},
					},
					declarative.VSpacer{},
				},
			},
		},
	}).Create()
	if err != nil {
		return fmt.Errorf("MainWindow.Create failed: %w", err)
	}
	defer a.window.Dispose()
	log.Printf("MainWindow created (hwnd=0x%x)", a.window.Handle())

	a.studio.host = host
	a.studio.placeholder = placeholder
	a.studio.notice = notice

	if err := a.setupTray(appIcon); err != nil {
		log.Printf("setupTray warning: %v", err)
	} else {
		defer func() {
			a.tray.Dispose()
			a.tray.ContextMenu().Dispose()
		}()
	}

	if reopenEvent != 0 {
		stopWatch := make(chan struct{})
		defer close(stopWatch)
		go func() {
			for {
				res, _ := windows.WaitForSingleObject(reopenEvent, 500)
				select {
				case <-stopWatch:
					return
				default:
				}
				if res == windows.WAIT_OBJECT_0 {
					log.Printf("Reopen event received — showing Studio window")
					a.onUI(a.showWindow)
				}
			}
		}()
	}

	a.window.Closing().Attach(func(cancel *bool, _ walk.CloseReason) {
		a.mu.Lock()
		quitting := a.quitting
		a.mu.Unlock()
		if quitting || a.tray == nil || !a.cfgStore.Get().CloseToTray {
			return
		}
		*cancel = true
		a.window.Hide()
	})

	a.window.SizeChanged().Attach(func() {
		a.studio.resize()
	})

	a.createPairing(server.AccessFull)
	if !background {
		a.showWindow()
	}
	a.studio.start(a)
	defer a.studio.close()

	go a.tel.Run(ctx)
	log.Printf("Entering walk message loop")
	a.window.Run()
	return nil
}

func (a *desktopApp) setupTray(icon *walk.Icon) error {
	tray, err := walk.NewNotifyIcon(a.window)
	if err != nil {
		return err
	}
	a.tray = tray
	_ = tray.SetIcon(icon)
	_ = tray.SetToolTip("Bấm Đỡ — Stream Deck")

	a.rebuildTrayMenu()

	tray.MouseUp().Attach(func(_, _ int, button walk.MouseButton) {
		if button == walk.LeftButton {
			a.showWindow()
		}
	})
	return tray.SetVisible(true)
}

func (a *desktopApp) rebuildTrayMenu() {
	if a.tray == nil || a.tray.ContextMenu() == nil {
		return
	}
	isEn := a.cfgStore.Get().Language == "en"
	tr := func(vi, en string) string {
		if isEn {
			return en
		}
		return vi
	}

	acts := a.tray.ContextMenu().Actions()
	_ = acts.Clear()

	openAct := walk.NewAction()
	_ = openAct.SetText(tr("Mở Bấm Đỡ Studio", "Open Bấm Đỡ Studio"))
	openAct.Triggered().Attach(func() { a.showWindow() })
	_ = acts.Add(openAct)

	newCodeAct := walk.NewAction()
	_ = newCodeAct.SetText(tr("Tạo mã ghép đôi mới", "New pairing code"))
	newCodeAct.Triggered().Attach(func() {
		a.createPairing(server.AccessFull)
		a.studio.pushState()
		a.showWindow()
	})
	_ = acts.Add(newCodeAct)

	cfg := a.deckStore.Get()
	if len(cfg.Profiles) > 0 {
		_ = acts.Add(walk.NewSeparatorAction())
		hdr := walk.NewAction()
		_ = hdr.SetText(tr("Chuyển Profile nhanh", "Switch Profile"))
		_ = hdr.SetEnabled(false)
		_ = acts.Add(hdr)

		for _, p := range cfg.Profiles {
			pid := p.ID
			pName := p.Name
			pAct := walk.NewAction()
			_ = pAct.SetText(pName)
			_ = pAct.SetCheckable(true)
			_ = pAct.SetChecked(pid == cfg.ActiveProfileID)
			pAct.Triggered().Attach(func() {
				if _, err := a.deckStore.SetActiveProfile(pid); err == nil {
					a.studio.pushState()
				}
			})
			_ = acts.Add(pAct)
		}
	}

	_ = acts.Add(walk.NewSeparatorAction())
	quitAct := walk.NewAction()
	_ = quitAct.SetText(tr("Thoát", "Quit"))
	quitAct.Triggered().Attach(func() { a.quit() })
	_ = acts.Add(quitAct)
}

func (a *desktopApp) showWindow() {
	if a.window == nil {
		return
	}
	a.window.Show()
	win.ShowWindow(a.window.Handle(), win.SW_RESTORE)
	win.SetForegroundWindow(a.window.Handle())
	a.window.BringToTop()
	a.studio.resize()
}

func bringExistingToFront() bool {
	title, err := windows.UTF16PtrFromString("Bấm Đỡ — Stream Deck Studio")
	if err != nil {
		return false
	}
	hwnd := win.FindWindow(nil, title)
	if hwnd == 0 {
		return false
	}
	win.ShowWindow(hwnd, win.SW_SHOW)
	win.ShowWindow(hwnd, win.SW_RESTORE)
	win.SetForegroundWindow(hwnd)
	return true
}

func (a *desktopApp) quit() {
	a.mu.Lock()
	a.quitting = true
	a.mu.Unlock()
	if a.window != nil {
		_ = a.window.Close()
	}
	walk.App().Exit(0)
}

func signalReopenRunningInstance() bool {
	ev, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, windows.StringToUTF16Ptr(reopenEventName))
	if err != nil || ev == 0 {
		return false
	}
	defer windows.CloseHandle(ev)
	return windows.SetEvent(ev) == nil
}

func (a *desktopApp) onUI(fn func()) {
	if a.window == nil {
		return
	}
	a.window.Synchronize(fn)
}

func (a *desktopApp) currentServer() *server.Server {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.srv
}

func (a *desktopApp) stopServer() {
	a.mu.Lock()
	srv := a.srv
	stop := a.stopAnnounce
	a.srv = nil
	a.stopAnnounce = nil
	a.mu.Unlock()
	if stop != nil {
		stop()
	}
	if srv != nil {
		_ = srv.Close()
	}
}

func (a *desktopApp) startBestNetwork(preferred string) error {
	nets, _ := localnet.Candidates()
	// Always provide loopback fallback so DeckHop still starts offline or on isolated machines.
	if len(nets) == 0 {
		nets = []localnet.Candidate{{
			Name:   "Loopback",
			IP:     netip.MustParseAddr("127.0.0.1"),
			Subnet: netip.MustParsePrefix("127.0.0.0/8"),
		}}
	}
	chosen := nets[0]
	if preferred != "" {
		if idx := slices.IndexFunc(nets, func(n localnet.Candidate) bool { return n.Name == preferred }); idx >= 0 {
			chosen = nets[idx]
		}
	}
	return a.bindNetwork(nets, chosen)
}

func (a *desktopApp) switchNetwork(name string) error {
	nets, _ := localnet.Candidates()
	if len(nets) == 0 {
		return errors.New("không tìm thấy mạng LAN hoặc Tailscale")
	}
	idx := slices.IndexFunc(nets, func(n localnet.Candidate) bool { return n.Name == name })
	if idx < 0 {
		idx = 0
	}
	if err := a.bindNetwork(nets, nets[idx]); err != nil {
		return err
	}
	cfg := a.cfgStore.Get()
	cfg.PreferredNetwork = nets[idx].Name
	_ = a.cfgStore.Save(cfg)
	a.createPairing(server.AccessFull)
	return nil
}

func (a *desktopApp) bindNetwork(all []localnet.Candidate, chosen localnet.Candidate) error {
	a.stopServer()
	port := a.cfgStore.Get().Port
	lanHost := ""
	if !chosen.Tailnet && chosen.Name != "Loopback" {
		lanHost = a.hostName + ".local"
	}
	srv, err := server.Start(server.Options{
		HostName:      a.hostName,
		LANHost:       lanHost,
		ListenIP:      chosen.IP,
		Port:          port,
		AllowedSubnet: chosen.Subnet,
		Deck:          a.deckStore,
		Runner:        a.runner,
		Telemetry:     a.tel,
		Icons:         a.iconStore,
		Remembered:    a.remStore,
		Settings:      a.cfgStore.Get,
		OnDevicesEvent: func() {
			a.studio.pushState()
		},
		OnSlider: a.handleSlider,
	})
	if err != nil {
		return fmt.Errorf("không mở được cổng %d trên %s: %w", port, chosen.IP, err)
	}

	var stopMDNS context.CancelFunc
	if lanHost != "" {
		stopMDNS, _ = localnet.Announce(chosen, lanHost, port, nil)
	}

	a.mu.Lock()
	a.srv = srv
	a.stopAnnounce = stopMDNS
	a.networks = all
	a.activeNetName = chosen.Name
	a.mu.Unlock()
	return nil
}

func (a *desktopApp) createPairing(access string) *server.PairingInfo {
	srv := a.currentServer()
	if srv == nil {
		return nil
	}
	info, err := srv.CreatePairing(access)
	if err != nil {
		return nil
	}
	return info
}

func (a *desktopApp) invalidateAudioCache() {
	a.mu.Lock()
	a.audioCacheAt = time.Time{}
	a.mu.Unlock()
}

func (a *desktopApp) collectExtraTelemetry() telemetry.ExtraSnapshot {
	a.mu.Lock()
	needAudio := time.Since(a.audioCacheAt) >= 3*time.Second
	devName := a.audioDevCache
	apps := a.audioAppsCache
	srv := a.srv
	a.mu.Unlock()

	if needAudio {
		devs := audio.ListOutputDevices()
		devName = ""
		for _, d := range devs {
			if d.Default {
				devName = d.Name
				break
			}
		}
		apps = audio.ListSessions()
		a.mu.Lock()
		a.audioDevCache = devName
		a.audioAppsCache = apps
		a.audioCacheAt = time.Now()
		a.mu.Unlock()
	}

	bright, brightOK := audio.ReadBrightness()
	haOK, haStates := a.haClient.Snapshot()
	var toggles map[string]bool
	if srv != nil {
		toggles = srv.ToggleStates()
	}
	return telemetry.ExtraSnapshot{
		AudioDevice:  devName,
		Brightness:   bright,
		BrightnessOK: brightOK,
		OBS:          a.obsClient.Status(),
		HAOK:         haOK,
		HAStates:     haStates,
		AudioApps:    apps,
		ToggleStates: toggles,
	}
}

func (a *desktopApp) handleSlider(ctx context.Context, kind, target string, value int) (int, error) {
	pct := audio.ClampPercent(value)
	switch kind {
	case "master_volume":
		st, err := a.runner.Platform().MediaAction("set_volume", pct)
		if err != nil {
			return pct, err
		}
		a.tel.RefreshNow()
		return st.Volume, nil
	case "app_volume":
		sess, err := audio.SetAppAudio(target, "set_volume", pct)
		if err != nil {
			return pct, err
		}
		a.invalidateAudioCache()
		a.tel.RefreshNow()
		return sess.Volume, nil
	case "brightness":
		v, err := audio.SetBrightness(pct)
		if err == nil {
			a.tel.RefreshNow()
		}
		return v, err
	case "obs_volume":
		if err := a.obsClient.SetInputVolume(ctx, target, pct); err != nil {
			return pct, err
		}
		return pct, nil
	default:
		return pct, fmt.Errorf("unknown slider kind %q", kind)
	}
}

func (a *desktopApp) snapshotForStudio() map[string]any {
	a.mu.Lock()
	srv := a.srv
	nets := slices.Clone(a.networks)
	activeNet := a.activeNetName
	a.mu.Unlock()

	var pairing *server.PairingInfo
	var devices []server.DeviceSummary
	addr := ""
	if srv != nil {
		pairing = srv.CurrentPairing()
		devices = srv.Devices()
		addr = srv.Address()
	}
	return map[string]any{
		"type":          "state",
		"appVersion":    config.AppVersion,
		"hostName":      a.hostName,
		"deck":          a.deckStore.Get(),
		"settings":      a.cfgStore.Get(),
		"telemetry":     a.tel.Latest(),
		"pairing":       pairing,
		"networks":      nets,
		"activeNetwork": activeNet,
		"activeAddress": addr,
		"devices":       devices,
		"soundClips":    a.soundStore.List(),
		"iconPacks":     a.iconStore.ListPacks(),
		"audioApps":     audio.ListSessions(),
		"audioDevices":  audio.ListOutputDevices(),
		"runningApps":   watcher.RunningWindowApps(),
		"templates":     deck.ListProfileTemplates(),
	}
}
