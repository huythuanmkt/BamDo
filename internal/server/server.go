package server

import (
	"context"
	"crypto/ed25519"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"deckhop/internal/actions"
	"deckhop/internal/config"
	"deckhop/internal/deck"
	"deckhop/internal/icons"
	"deckhop/internal/telemetry"
)

//go:embed all:web
var webAssets embed.FS

const (
	challengeContext = "DeckHop reconnect v1\n"
	challengeTTL     = 30 * time.Second
)

// DeviceSummary describes a connected or remembered device shown in PC Studio.
type DeviceSummary struct {
	ID                uint64    `json:"id"`
	PubKey            string    `json:"pubKey,omitempty"`
	Label             string    `json:"label"`
	Access            string    `json:"access"`
	AssignedProfileID string    `json:"assignedProfileId,omitempty"` // "" = follow PC
	Online            bool      `json:"online"`
	Remembered        bool      `json:"remembered"`
	LastSeen          time.Time `json:"lastSeen"`
}

type phoneSession struct {
	ID                uint64
	Token             string
	PubKey            string
	Label             string
	Access            string
	AssignedProfileID string
	Expires           time.Time
	LastSeen          time.Time
	Online            bool
	lastSeq           uint64
	lastRes           actions.Result
}

func (p *phoneSession) DeviceView() DeviceSummary {
	return DeviceSummary{
		ID:                p.ID,
		PubKey:            p.PubKey,
		Label:             p.Label,
		Access:            p.Access,
		AssignedProfileID: p.AssignedProfileID,
		Online:            p.Online,
		Remembered:        p.PubKey != "",
		LastSeen:          p.LastSeen,
	}
}

type pendingChallenge struct {
	pubKey string
	until  time.Time
}

// SliderHandler applies a tactile Touch Slider drag (master_volume, app_volume, brightness, obs_volume).
type SliderHandler func(ctx context.Context, kind, target string, value int) (int, error)

// Options configures a DeckHop LAN server instance.
type Options struct {
	HostName       string
	LANHost        string // e.g. "MyPC.local"
	ListenIP       netip.Addr
	Port           uint16
	AllowedSubnet  netip.Prefix
	Deck           *deck.Store
	Runner         *actions.Runner
	Telemetry      *telemetry.Service
	Icons          *icons.Store
	Remembered     *RememberedStore
	Settings       func() config.Settings
	OnDevicesEvent func()
	OnSlider       SliderHandler
}

// Server serves the Phone/Tablet Stream Deck PWA, pairing APIs, and real-time WebSocket hub.
type Server struct {
	hostName   string
	lanHost    string
	address    string
	subnet     netip.Prefix
	deck       *deck.Store
	runner     *actions.Runner
	telemetry  *telemetry.Service
	icons      *icons.Store
	remembered *RememberedStore
	settingsFn func() config.Settings
	onDevices  func()
	onSlider   SliderHandler

	listener net.Listener
	httpSrv  *http.Server
	mux      *http.ServeMux

	mu           sync.Mutex
	closed       bool
	pairing      *PairingInfo
	nextDeviceID uint64
	sessions     map[string]*phoneSession
	challenges   map[string]pendingChallenge
	clients      map[*wsClient]bool
	toggleStates map[string]bool
}

// Start binds the TCP listener and begins serving requests.
func Start(opts Options) (*Server, error) {
	if opts.Deck == nil || opts.Runner == nil || opts.Telemetry == nil {
		return nil, errors.New("deck, runner, and telemetry are required")
	}
	if opts.Remembered == nil {
		opts.Remembered, _ = OpenRemembered("")
	}
	listenAddr := fmt.Sprintf("%s:%d", opts.ListenIP.String(), opts.Port)
	if !opts.ListenIP.IsValid() {
		listenAddr = fmt.Sprintf("127.0.0.1:%d", opts.Port)
	}
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return nil, err
	}
	actualAddr := ln.Addr().String()
	hostName := opts.HostName
	if hostName == "" {
		hostName = "Bấm Đỡ PC"
	}

	s := &Server{
		hostName:   hostName,
		lanHost:    opts.LANHost,
		address:    actualAddr,
		subnet:     opts.AllowedSubnet,
		deck:       opts.Deck,
		runner:     opts.Runner,
		telemetry:  opts.Telemetry,
		icons:      opts.Icons,
		remembered: opts.Remembered,
		settingsFn:   opts.Settings,
		onDevices:    opts.OnDevicesEvent,
		onSlider:     opts.OnSlider,
		listener:     ln,
		mux:          http.NewServeMux(),
		sessions:     make(map[string]*phoneSession),
		challenges:   make(map[string]pendingChallenge),
		clients:      make(map[*wsClient]bool),
		toggleStates: make(map[string]bool),
	}
	s.registerRoutes()
	s.httpSrv = &http.Server{
		Handler:           s.mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		_ = s.httpSrv.Serve(ln)
	}()
	return s, nil
}

func (s *Server) Address() string { return s.address }
func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	clients := make([]*wsClient, 0, len(s.clients))
	for c := range s.clients {
		clients = append(clients, c)
	}
	s.mu.Unlock()

	for _, c := range clients {
		c.shutdown()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return s.httpSrv.Shutdown(ctx)
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /api/info", s.handleInfo)
	s.mux.HandleFunc("POST /api/pair/token", s.handlePairToken)
	s.mux.HandleFunc("POST /api/pair/code", s.handlePairCode)
	s.mux.HandleFunc("POST /api/auth/challenge", s.handleChallenge)
	s.mux.HandleFunc("POST /api/auth/verify", s.handleVerify)
	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("POST /api/trigger", s.handleTriggerHTTP)
	s.mux.HandleFunc("GET /api/icons/{id}", s.handleIcon)
	s.mux.HandleFunc("GET /api/packs/{packId}/{file}", s.handlePackIcon)
	s.mux.HandleFunc("GET /api/ws", s.handleWS)

	sub, err := fs.Sub(webAssets, "web")
	if err == nil {
		fileServer := http.FileServer(http.FS(sub))
		s.mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !s.requestAllowed(r) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Referrer-Policy", "no-referrer")
			if r.URL.Path == "/" || strings.HasSuffix(r.URL.Path, ".html") {
				w.Header().Set("Cache-Control", "no-store")
			}
			fileServer.ServeHTTP(w, r)
		}))
	}
}

func (s *Server) requestAllowed(r *http.Request) bool {
	if !s.subnet.IsValid() {
		return true
	}
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := peer.Addr().Unmap()
	return ip.IsLoopback() || s.subnet.Contains(ip)
}

// CreatePairing generates a fresh single-use QR + 6-digit code valid for 2 minutes.
func (s *Server) CreatePairing(access string) (*PairingInfo, error) {
	info, err := newPairing(s.address, access, time.Now())
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.pairing = info
	s.mu.Unlock()
	return info, nil
}

// CurrentPairing returns the active pairing code if unexpired, or nil.
func (s *Server) CurrentPairing() *PairingInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pairing == nil || !time.Now().Before(s.pairing.Expires) {
		s.pairing = nil
		return nil
	}
	cp := *s.pairing
	return &cp
}

func (s *Server) CancelPairing() {
	s.mu.Lock()
	s.pairing = nil
	s.mu.Unlock()
}

// Devices returns active sessions merged with remembered devices.
func (s *Server) Devices() []DeviceSummary {
	s.mu.Lock()
	now := time.Now()
	var list []DeviceSummary
	seenPub := make(map[string]bool)
	for tok, sess := range s.sessions {
		if !now.Before(sess.Expires) {
			delete(s.sessions, tok)
			continue
		}
		list = append(list, sess.DeviceView())
		if sess.PubKey != "" {
			seenPub[sess.PubKey] = true
		}
	}
	s.mu.Unlock()

	for _, rem := range s.remembered.List() {
		if seenPub[rem.PubKey] {
			continue
		}
		list = append(list, DeviceSummary{
			PubKey:            rem.PubKey,
			Label:             rem.Label,
			Access:            rem.Access,
			AssignedProfileID: rem.AssignedProfileID,
			Online:            false,
			Remembered:        true,
			LastSeen:          rem.LastSeen,
		})
	}
	slices.SortFunc(list, func(a, b DeviceSummary) int {
		if a.Online != b.Online {
			if a.Online {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Label, b.Label)
	})
	return list
}

func (s *Server) RevokeDevice(id uint64, pubKey string) {
	if pubKey != "" {
		s.remembered.Remove(pubKey)
	}
	s.mu.Lock()
	var dropClients []*wsClient
	for tok, sess := range s.sessions {
		if (id > 0 && sess.ID == id) || (pubKey != "" && sess.PubKey == pubKey) {
			delete(s.sessions, tok)
			for c := range s.clients {
				if c.session == sess {
					dropClients = append(dropClients, c)
				}
			}
		}
	}
	s.mu.Unlock()
	revokedMsg, _ := json.Marshal(map[string]any{"type": "revoked", "reason": "revoked_by_pc"})
	for _, c := range dropClients {
		c.enqueue(revokedMsg)
		c.shutdown()
	}
	s.notifyDevicesChanged()
}

func (s *Server) RevokeAll() {
	s.remembered.Clear()
	s.mu.Lock()
	s.sessions = make(map[string]*phoneSession)
	clients := make([]*wsClient, 0, len(s.clients))
	for c := range s.clients {
		clients = append(clients, c)
	}
	s.mu.Unlock()
	revokedMsg, _ := json.Marshal(map[string]any{"type": "revoked", "reason": "revoked_all"})
	for _, c := range clients {
		c.enqueue(revokedMsg)
		c.shutdown()
	}
	s.notifyDevicesChanged()
}

func (s *Server) SetDeviceAccess(id uint64, pubKey, access string) {
	access = normalizeAccess(access)
	if pubKey != "" {
		s.remembered.SetAccess(pubKey, access)
	}
	s.mu.Lock()
	var updateClients []*wsClient
	for _, sess := range s.sessions {
		if (id > 0 && sess.ID == id) || (pubKey != "" && sess.PubKey == pubKey) {
			sess.Access = access
			for c := range s.clients {
				if c.session == sess {
					updateClients = append(updateClients, c)
				}
			}
		}
	}
	s.mu.Unlock()
	msg, _ := json.Marshal(map[string]any{"type": "access", "access": access})
	for _, c := range updateClients {
		c.enqueue(msg)
	}
	s.notifyDevicesChanged()
}

func (s *Server) RenameDevice(id uint64, pubKey, label string) {
	label = sanitizeLabel(label, "")
	if label == "" {
		return
	}
	if pubKey != "" {
		s.remembered.Rename(pubKey, label)
	}
	s.mu.Lock()
	for _, sess := range s.sessions {
		if (id > 0 && sess.ID == id) || (pubKey != "" && sess.PubKey == pubKey) {
			sess.Label = label
		}
	}
	s.mu.Unlock()
	s.notifyDevicesChanged()
}

// SetDeviceProfile pins an individual device to a specific Profile (Multi-Deck),
// or clears it (profileID == "") so the device follows PC's active profile.
func (s *Server) SetDeviceProfile(id uint64, pubKey, profileID string) {
	profileID = strings.TrimSpace(profileID)
	if pubKey != "" {
		s.remembered.SetAssignedProfile(pubKey, profileID)
	}
	s.mu.Lock()
	var updateClients []*wsClient
	for _, sess := range s.sessions {
		if (id > 0 && sess.ID == id) || (pubKey != "" && sess.PubKey == pubKey) {
			sess.AssignedProfileID = profileID
			for c := range s.clients {
				if c.session == sess {
					updateClients = append(updateClients, c)
				}
			}
		}
	}
	s.mu.Unlock()
	msg, _ := json.Marshal(map[string]any{"type": "assigned_profile", "profileId": profileID})
	for _, c := range updateClients {
		c.enqueue(msg)
	}
	s.notifyDevicesChanged()
}

// ToggleStates returns a copy of current Multi-State tile toggle states.
func (s *Server) ToggleStates() map[string]bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := make(map[string]bool, len(s.toggleStates))
	for k, v := range s.toggleStates {
		cp[k] = v
	}
	return cp
}

// --- HTTP Handlers ---

func (s *Server) handleInfo(w http.ResponseWriter, r *http.Request) {
	if !s.requestAllowed(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "lan_required"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"host":     s.hostName,
		"lanHost":  s.lanHost,
		"settings": s.phoneSettings(),
	})
}

type pairRequest struct {
	Token      string `json:"token,omitempty"`
	Code       string `json:"code,omitempty"`
	PubKey     string `json:"pubKey,omitempty"`
	DeviceName string `json:"deviceName,omitempty"`
}

func (s *Server) handlePairToken(w http.ResponseWriter, r *http.Request) {
	if !s.requestAllowed(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "lan_required"})
		return
	}
	var req pairRequest
	if !readJSON(w, r, &req) {
		return
	}
	s.mu.Lock()
	p := s.pairing
	if p == nil || !time.Now().Before(p.Expires) {
		s.pairing = nil
		s.mu.Unlock()
		writeJSON(w, http.StatusGone, map[string]string{"error": "code_expired"})
		return
	}
	if subtle.ConstantTimeCompare([]byte(req.Token), []byte(p.Token)) != 1 {
		s.mu.Unlock()
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_code"})
		return
	}
	access := p.Access
	s.pairing = nil
	sess := s.issueSessionLocked(req.PubKey, req.DeviceName, access)
	s.mu.Unlock()

	s.notifyDevicesChanged()
	writeJSON(w, http.StatusOK, s.sessionReply(sess))
}

func (s *Server) handlePairCode(w http.ResponseWriter, r *http.Request) {
	if !s.requestAllowed(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "lan_required"})
		return
	}
	var req pairRequest
	if !readJSON(w, r, &req) {
		return
	}
	digits := normalizeDigits(req.Code)
	s.mu.Lock()
	p := s.pairing
	if p == nil || !time.Now().Before(p.Expires) {
		s.pairing = nil
		s.mu.Unlock()
		writeJSON(w, http.StatusGone, map[string]string{"error": "code_expired"})
		return
	}
	if len(digits) != 6 || subtle.ConstantTimeCompare([]byte(digits), []byte(p.RawDigits)) != 1 {
		p.WrongTries++
		locked := p.WrongTries >= MaxTypedCodeTries
		if locked {
			s.pairing = nil
		}
		s.mu.Unlock()
		if locked {
			writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too_many_tries"})
		} else {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_code"})
		}
		return
	}
	access := p.Access
	s.pairing = nil
	sess := s.issueSessionLocked(req.PubKey, req.DeviceName, access)
	s.mu.Unlock()

	s.notifyDevicesChanged()
	writeJSON(w, http.StatusOK, s.sessionReply(sess))
}

func (s *Server) handleChallenge(w http.ResponseWriter, r *http.Request) {
	if !s.requestAllowed(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "lan_required"})
		return
	}
	var req struct {
		PubKey string `json:"pubKey"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if _, ok := s.remembered.Lookup(req.PubKey); !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "device_unknown"})
		return
	}
	nonce := randomToken(24)
	s.mu.Lock()
	now := time.Now()
	for k, v := range s.challenges {
		if !now.Before(v.until) {
			delete(s.challenges, k)
		}
	}
	s.challenges[nonce] = pendingChallenge{pubKey: req.PubKey, until: now.Add(challengeTTL)}
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]string{"nonce": nonce})
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {
	if !s.requestAllowed(r) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "lan_required"})
		return
	}
	var req struct {
		PubKey    string `json:"pubKey"`
		Nonce     string `json:"nonce"`
		Signature string `json:"signature"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	s.mu.Lock()
	ch, ok := s.challenges[req.Nonce]
	delete(s.challenges, req.Nonce)
	s.mu.Unlock()
	if !ok || !time.Now().Before(ch.until) || ch.pubKey != req.PubKey {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "challenge_invalid"})
		return
	}
	rem, ok := s.remembered.Lookup(req.PubKey)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "device_unknown"})
		return
	}
	pubBytes, ok := validPubKey(req.PubKey)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_key"})
		return
	}
	sig, err := base64.StdEncoding.DecodeString(req.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_signature"})
		return
	}
	if !ed25519.Verify(pubBytes, []byte(challengeContext+req.Nonce), sig) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_signature"})
		return
	}
	s.remembered.Touch(req.PubKey)
	s.mu.Lock()
	sess := s.issueSessionLocked(rem.PubKey, rem.Label, rem.Access)
	s.mu.Unlock()
	s.notifyDevicesChanged()
	writeJSON(w, http.StatusOK, s.sessionReply(sess))
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	sess := s.validateSession(bearerToken(r))
	if sess == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "pair_required"})
		return
	}
	s.touchSession(sess)
	writeJSON(w, http.StatusOK, map[string]any{
		"host":      s.hostName,
		"access":    s.sessionAccess(sess),
		"device":    sess.DeviceView(),
		"settings":  s.phoneSettings(),
		"deck":      s.deck.Get(),
		"telemetry": s.telemetry.Latest(),
	})
}

func (s *Server) handleTriggerHTTP(w http.ResponseWriter, r *http.Request) {
	sess := s.validateSession(bearerToken(r))
	if sess == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "pair_required"})
		return
	}
	var req struct {
		ProfileID string `json:"profileId"`
		TileID    string `json:"tileId"`
		Sequence  uint64 `json:"sequence"`
		Confirmed bool   `json:"confirmed"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	s.touchSession(sess)
	res := s.executeTile(r.Context(), sess, req.ProfileID, req.TileID, req.Sequence, req.Confirmed)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleIcon(w http.ResponseWriter, r *http.Request) {
	if !s.requestAllowed(r) || s.icons == nil {
		http.NotFound(w, r)
		return
	}
	id := r.PathValue("id")
	data, contentType, err := s.icons.Read(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(data)
}

func (s *Server) handlePackIcon(w http.ResponseWriter, r *http.Request) {
	if !s.requestAllowed(r) || s.icons == nil {
		http.NotFound(w, r)
		return
	}
	packID := r.PathValue("packId")
	file := r.PathValue("file")
	data, contentType, err := s.icons.ReadPackIcon(packID, file)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(data)
}

// --- Session & Helper utilities ---

func (s *Server) issueSessionLocked(pubKey, deviceName, access string) *phoneSession {
	s.nextDeviceID++
	label := sanitizeLabel(deviceName, fmt.Sprintf("Phone %d", s.nextDeviceID))
	rememberedKey := ""
	assignedProfile := ""
	if pubKey != "" {
		if dev, err := s.remembered.Upsert(pubKey, label, access); err == nil {
			rememberedKey = dev.PubKey
			label = dev.Label
			assignedProfile = dev.AssignedProfileID
		}
	}
	now := time.Now()
	tok := randomToken(24)
	sess := &phoneSession{
		ID:                s.nextDeviceID,
		Token:             tok,
		PubKey:            rememberedKey,
		Label:             label,
		Access:            normalizeAccess(access),
		AssignedProfileID: assignedProfile,
		Expires:           now.Add(SessionLifetime),
		LastSeen:          now,
	}
	s.sessions[tok] = sess
	return sess
}

func (s *Server) validateSession(token string) *phoneSession {
	if token == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sess := s.sessions[token]
	if sess == nil {
		return nil
	}
	if !time.Now().Before(sess.Expires) {
		delete(s.sessions, token)
		return nil
	}
	return sess
}

func (s *Server) touchSession(sess *phoneSession) {
	s.mu.Lock()
	sess.LastSeen = time.Now()
	s.mu.Unlock()
}

func (s *Server) sessionAccess(sess *phoneSession) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return sess.Access
}

func (s *Server) sessionReply(sess *phoneSession) map[string]any {
	return map[string]any{
		"token":    sess.Token,
		"host":     s.hostName,
		"lanHost":  s.lanHost,
		"access":   sess.Access,
		"device":   sess.DeviceView(),
		"settings": s.phoneSettings(),
		"deck":     s.deck.Get(),
	}
}

func (s *Server) phoneSettings() map[string]any {
	cfg := config.Default()
	if s.settingsFn != nil {
		cfg = s.settingsFn()
	}
	return mapPhoneSettings(cfg)
}

func mapPhoneSettings(cfg config.Settings) map[string]any {
	return map[string]any{
		"language":         cfg.Language,
		"keepPhoneAwake":   cfg.KeepPhoneAwake,
		"hapticFeedback":   cfg.HapticFeedback,
		"confirmDangerous": cfg.ConfirmDangerous,
		"boardWidgets":     cfg.BoardWidgets,
	}
}

func (s *Server) notifyDevicesChanged() {
	if s.onDevices != nil {
		go s.onDevices()
	}
}

func bearerToken(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
