package server

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"deckhop/internal/actions"
	"deckhop/internal/config"
	"deckhop/internal/deck"
	"deckhop/internal/telemetry"
)

var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 8192,
	// Origin is validated by private-network check + explicit Bearer token frame.
	CheckOrigin: func(r *http.Request) bool { return true },
}

type wsClient struct {
	conn    *websocket.Conn
	session *phoneSession
	send    chan []byte
	closeMu sync.Mutex
	closed  bool
}

func (c *wsClient) enqueue(payload []byte) {
	c.closeMu.Lock()
	defer c.closeMu.Unlock()
	if c.closed {
		return
	}
	select {
	case c.send <- payload:
	default:
		// Drop stale telemetry frames if client is lagging.
	}
}

func (c *wsClient) shutdown() {
	c.closeMu.Lock()
	if !c.closed {
		c.closed = true
		close(c.send)
	}
	c.closeMu.Unlock()
	_ = c.conn.Close()
}

type wsInbound struct {
	Type      string `json:"type"`
	Token     string `json:"token,omitempty"`
	TileID    string `json:"tileId,omitempty"`
	ProfileID string `json:"profileId,omitempty"`
	Sequence  uint64 `json:"sequence,omitempty"`
	Confirmed bool   `json:"confirmed,omitempty"`
	Mode      string `json:"mode,omitempty"`
	Target    string `json:"target,omitempty"`
	Kind      string `json:"kind,omitempty"`
	Value     int    `json:"value,omitempty"`
	TS        int64  `json:"ts,omitempty"`
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	if !s.requestAllowed(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	conn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	// Authenticate using Authorization header or first JSON auth frame within 5s.
	token := bearerToken(r)
	if token == "" {
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		_, data, err := conn.ReadMessage()
		if err != nil {
			_ = conn.Close()
			return
		}
		var first wsInbound
		if json.Unmarshal(data, &first) != nil || first.Type != "auth" {
			_ = conn.WriteJSON(map[string]any{"type": "error", "code": "auth_required"})
			_ = conn.Close()
			return
		}
		token = first.Token
	}

	sess := s.validateSession(token)
	if sess == nil {
		_ = conn.WriteJSON(map[string]any{"type": "revoked", "reason": "unauthorized"})
		_ = conn.Close()
		return
	}
	_ = conn.SetReadDeadline(time.Time{})

	client := &wsClient{
		conn:    conn,
		session: sess,
		send:    make(chan []byte, 32),
	}
	s.registerClient(client)
	defer s.unregisterClient(client)

	// Send initial hello payload with full deck, telemetry, toggle states, and client settings.
	hello, _ := json.Marshal(map[string]any{
		"type":              "hello",
		"host":              s.hostName,
		"lanHost":           s.lanHost,
		"access":            sess.Access,
		"assignedProfileId": sess.AssignedProfileID,
		"device":            sess.DeviceView(),
		"settings":          s.phoneSettings(),
		"deck":              s.deck.Get(),
		"telemetry":         s.telemetry.Latest(),
		"toggleStates":      s.ToggleStates(),
	})
	client.enqueue(hello)

	go s.writePump(client)
	s.readPump(client)
}

func (s *Server) writePump(c *wsClient) {
	ping := time.NewTicker(25 * time.Second)
	defer func() {
		ping.Stop()
		_ = c.conn.Close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(6 * time.Second))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, nil)
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ping.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(6 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (s *Server) readPump(c *wsClient) {
	defer c.shutdown()
	c.conn.SetReadLimit(64 << 10)
	_ = c.conn.SetReadDeadline(time.Now().Add(65 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(65 * time.Second))
		s.touchSession(c.session)
		return nil
	})
	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		_ = c.conn.SetReadDeadline(time.Now().Add(65 * time.Second))
		s.touchSession(c.session)

		var msg wsInbound
		if json.Unmarshal(data, &msg) != nil {
			continue
		}
		switch msg.Type {
		case "ping":
			out, _ := json.Marshal(map[string]any{"type": "pong", "ts": msg.TS})
			c.enqueue(out)
		case "trigger":
			go func(m wsInbound) {
				res := s.executeTile(context.Background(), c.session, m.ProfileID, m.TileID, m.Sequence, m.Confirmed)
				out, _ := json.Marshal(map[string]any{
					"type":     "action_result",
					"tileId":   m.TileID,
					"sequence": m.Sequence,
					"result":   res,
				})
				c.enqueue(out)
			}(msg)
		case "pomodoro":
			if s.sessionAccess(c.session) != AccessFull {
				continue
			}
			_ = s.telemetry.HandlePomodoro(msg.Mode)
		case "media":
			if s.sessionAccess(c.session) != AccessFull {
				continue
			}
			go func(target string) {
				_ = s.runner.Execute(context.Background(), deck.ActionSpec{Kind: "media", Target: target})
			}(msg.Target)
		case "mic":
			if s.sessionAccess(c.session) != AccessFull {
				continue
			}
			go func(mode string) {
				if mode == "" {
					mode = "toggle"
				}
				_ = s.runner.Execute(context.Background(), deck.ActionSpec{Kind: "mic", Target: mode})
			}(msg.Mode)
		case "weather_refresh":
			s.telemetry.RefreshWeatherNow()
		case "profile":
			if s.sessionAccess(c.session) != AccessFull {
				continue
			}
			_, _ = s.deck.SetActiveProfile(msg.ProfileID)
		case "slider":
			if s.sessionAccess(c.session) != AccessFull || s.onSlider == nil {
				continue
			}
			go func(kind, target string, val int) {
				_, _ = s.onSlider(context.Background(), kind, target, val)
			}(msg.Kind, msg.Target, msg.Value)
		}
	}
}

func (s *Server) registerClient(c *wsClient) {
	s.mu.Lock()
	s.clients[c] = true
	c.session.Online = true
	c.session.LastSeen = time.Now()
	s.mu.Unlock()
	s.notifyDevicesChanged()
}

func (s *Server) unregisterClient(c *wsClient) {
	s.mu.Lock()
	delete(s.clients, c)
	stillOnline := false
	for other := range s.clients {
		if other.session == c.session {
			stillOnline = true
			break
		}
	}
	c.session.Online = stillOnline
	s.mu.Unlock()
	s.notifyDevicesChanged()
}

func (s *Server) broadcast(payload []byte) {
	s.mu.Lock()
	clients := make([]*wsClient, 0, len(s.clients))
	for c := range s.clients {
		clients = append(clients, c)
	}
	s.mu.Unlock()
	for _, c := range clients {
		c.enqueue(payload)
	}
}

func (s *Server) BroadcastDeck(cfg deck.Config) {
	msg, err := json.Marshal(map[string]any{"type": "deck", "deck": cfg})
	if err == nil {
		s.broadcast(msg)
	}
}

func (s *Server) BroadcastTelemetry(snap telemetry.Snapshot) {
	msg, err := json.Marshal(map[string]any{"type": "telemetry", "telemetry": snap})
	if err == nil {
		s.broadcast(msg)
	}
}

func (s *Server) BroadcastSettings(cfg config.Settings) {
	msg, err := json.Marshal(map[string]any{
		"type":     "settings",
		"settings": mapPhoneSettings(cfg),
	})
	if err == nil {
		s.broadcast(msg)
	}
}

func (s *Server) executeTile(ctx context.Context, sess *phoneSession, profileID, tileID string, seq uint64, confirmed bool) actions.Result {
	if s.sessionAccess(sess) != AccessFull {
		return actions.Result{OK: false, Message: "view-only permission"}
	}
	if seq > 0 {
		s.mu.Lock()
		if sess.lastSeq == seq {
			prev := sess.lastRes
			s.mu.Unlock()
			return prev
		}
		s.mu.Unlock()
	}

	cfg := s.deck.Get()
	tile, ok := cfg.FindTile(profileID, tileID)
	if !ok {
		return actions.Result{OK: false, Message: "tile not found"}
	}
	if tile.Action.Confirm && !confirmed {
		return actions.Result{OK: false, Message: "confirmation_required"}
	}

	actToRun := tile.Action
	var toggled bool
	var nextToggleState bool
	if tile.Toggle != nil && tile.Toggle.Enabled {
		s.mu.Lock()
		cur := s.toggleStates[tile.ID]
		nextToggleState = !cur
		s.toggleStates[tile.ID] = nextToggleState
		s.mu.Unlock()
		toggled = true
		// When turning OFF (cur was true), execute ActionOn if configured; otherwise reuse primary Action.
		if cur && tile.Toggle.ActionOn != nil && tile.Toggle.ActionOn.Kind != "" && tile.Toggle.ActionOn.Kind != "none" {
			actToRun = *tile.Toggle.ActionOn
		}
	}

	res := s.runner.Execute(ctx, actToRun)
	if toggled {
		msg, _ := json.Marshal(map[string]any{
			"type":         "toggle_states",
			"toggleStates": s.ToggleStates(),
			"tileId":       tile.ID,
			"on":           nextToggleState,
		})
		s.broadcast(msg)
	}
	if seq > 0 {
		s.mu.Lock()
		sess.lastSeq = seq
		sess.lastRes = res
		s.mu.Unlock()
	}
	return res
}
