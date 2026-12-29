package obs

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"

	"deckhop/internal/actions"
	"deckhop/internal/deck"
)

// Status represents live OBS Studio state streamed to phones & PC Studio.
type Status struct {
	Enabled      bool     `json:"enabled"`
	Connected    bool     `json:"connected"`
	Streaming    bool     `json:"streaming"`
	Recording    bool     `json:"recording"`
	RecordPaused bool     `json:"recordPaused"`
	Scene        string   `json:"scene,omitempty"`
	StreamTime   string   `json:"streamTime,omitempty"`
	RecordTime   string   `json:"recordTime,omitempty"`
	Scenes       []string `json:"scenes,omitempty"`
	Error        string   `json:"error,omitempty"`
}

type obsPacket struct {
	Op int             `json:"op"`
	D  json.RawMessage `json:"d"`
}

type pendingReq struct {
	ch chan obsResponse
}

type obsResponse struct {
	OK   bool
	Code int
	Data json.RawMessage
	Msg  string
}

// Client manages a persistent auto-reconnecting OBS WebSocket v5 connection.
type Client struct {
	mu          sync.RWMutex
	enabled     bool
	url         string
	password    string
	status      Status
	conn        *websocket.Conn
	writeMu     sync.Mutex
	pending     map[string]chan obsResponse
	reqSeq      atomic.Uint64
	reconfigCh  chan struct{}
	onChange    func()
}

func New(onChange func()) *Client {
	return &Client{
		url:        "ws://127.0.0.1:4455",
		pending:    make(map[string]chan obsResponse),
		reconfigCh: make(chan struct{}, 1),
		onChange:   onChange,
	}
}

func (c *Client) Configure(enabled bool, url, password string) {
	url = strings.TrimSpace(url)
	if url == "" {
		url = "ws://127.0.0.1:4455"
	}
	c.mu.Lock()
	changed := c.enabled != enabled || c.url != url || c.password != password
	c.enabled = enabled
	c.url = url
	c.password = password
	c.status.Enabled = enabled
	if !enabled {
		c.status.Connected = false
		c.status.Error = ""
		if c.conn != nil {
			_ = c.conn.Close()
			c.conn = nil
		}
	}
	c.mu.Unlock()

	if changed {
		select {
		case c.reconfigCh <- struct{}{}:
		default:
		}
		c.notify()
	}
}

func (c *Client) Status() Status {
	c.mu.RLock()
	defer c.mu.RUnlock()
	cp := c.status
	if len(c.status.Scenes) > 0 {
		cp.Scenes = append([]string(nil), c.status.Scenes...)
	}
	return cp
}

// Run maintains the OBS WebSocket v5 connection in the background.
func (c *Client) Run(ctx context.Context) {
	for {
		// Drain any pending reconfig signal before dialing with the latest config.
		select {
		case <-c.reconfigCh:
		default:
		}
		c.mu.RLock()
		en, addr, pass := c.enabled, c.url, c.password
		c.mu.RUnlock()

		if !en {
			select {
			case <-ctx.Done():
				return
			case <-c.reconfigCh:
				continue
			}
		}

		err := c.connectAndServe(ctx, addr, pass)
		c.mu.Lock()
		c.status.Connected = false
		if c.enabled && err != nil {
			c.status.Error = err.Error()
		}
		c.mu.Unlock()
		c.notify()

		select {
		case <-ctx.Done():
			return
		case <-c.reconfigCh:
		case <-time.After(4 * time.Second):
		}
	}
}

func (c *Client) connectAndServe(ctx context.Context, addr, password string) error {
	dialer := websocket.Dialer{HandshakeTimeout: 4 * time.Second}
	conn, _, err := dialer.DialContext(ctx, addr, nil)
	if err != nil {
		return fmt.Errorf("không kết nối được OBS (%s)", addr)
	}
	defer func() {
		c.mu.Lock()
		if c.conn == conn {
			c.conn = nil
		}
		for id, ch := range c.pending {
			close(ch)
			delete(c.pending, id)
		}
		c.mu.Unlock()
		_ = conn.Close()
	}()

	// Step 1: Read Op 0 (Hello)
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	_, raw, err := conn.ReadMessage()
	if err != nil {
		return err
	}
	var helloPkt obsPacket
	if err := json.Unmarshal(raw, &helloPkt); err != nil || helloPkt.Op != 0 {
		return errors.New("invalid OBS Hello frame")
	}
	var helloData struct {
		Authentication *struct {
			Challenge string `json:"challenge"`
			Salt      string `json:"salt"`
		} `json:"authentication"`
	}
	_ = json.Unmarshal(helloPkt.D, &helloData)

	// Step 2: Send Op 1 (Identify)
	ident := map[string]any{
		"rpcVersion":         1,
		"eventSubscriptions": 1 | 4 | 64, // General + Scenes + Outputs
	}
	if helloData.Authentication != nil {
		ident["authentication"] = computeOBSAuth(password, helloData.Authentication.Salt, helloData.Authentication.Challenge)
	}
	if err := conn.WriteJSON(map[string]any{"op": 1, "d": ident}); err != nil {
		return err
	}

	// Step 3: Read Op 2 (Identified)
	_, raw, err = conn.ReadMessage()
	if err != nil {
		return errors.New("xác thực OBS thất bại (sai mật khẩu WebSocket)")
	}
	var idPkt obsPacket
	if err := json.Unmarshal(raw, &idPkt); err != nil || idPkt.Op != 2 {
		return errors.New("OBS từ chối xác thực")
	}
	_ = conn.SetReadDeadline(time.Time{})

	c.mu.Lock()
	c.conn = conn
	c.status.Connected = true
	c.status.Error = ""
	c.mu.Unlock()
	c.notify()

	// Refresh initial OBS state + periodic status ticker
	go c.refreshAllState(ctx)

	stopCh := make(chan struct{})
	defer close(stopCh)
	go func() {
		t := time.NewTicker(3 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				_ = conn.Close()
				return
			case <-c.reconfigCh:
				_ = conn.Close()
				return
			case <-stopCh:
				return
			case <-t.C:
				c.refreshOutputStatus(ctx)
			}
		}
	}()

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		var pkt obsPacket
		if json.Unmarshal(data, &pkt) != nil {
			continue
		}
		switch pkt.Op {
		case 5: // Event
			c.handleEvent(pkt.D)
		case 7: // RequestResponse
			c.handleResponse(pkt.D)
		}
	}
}

func (c *Client) handleEvent(raw json.RawMessage) {
	var ev struct {
		EventType string          `json:"eventType"`
		EventData json.RawMessage `json:"eventData"`
	}
	if json.Unmarshal(raw, &ev) != nil {
		return
	}
	changed := false
	switch ev.EventType {
	case "CurrentProgramSceneChanged":
		var d struct {
			SceneName string `json:"sceneName"`
		}
		if json.Unmarshal(ev.EventData, &d) == nil {
			c.mu.Lock()
			c.status.Scene = d.SceneName
			c.mu.Unlock()
			changed = true
		}
	case "StreamStateChanged":
		var d struct {
			OutputActive bool `json:"outputActive"`
		}
		if json.Unmarshal(ev.EventData, &d) == nil {
			c.mu.Lock()
			c.status.Streaming = d.OutputActive
			if !d.OutputActive {
				c.status.StreamTime = ""
			}
			c.mu.Unlock()
			changed = true
		}
	case "RecordStateChanged":
		var d struct {
			OutputActive bool   `json:"outputActive"`
			OutputState  string `json:"outputState"`
		}
		if json.Unmarshal(ev.EventData, &d) == nil {
			c.mu.Lock()
			c.status.Recording = d.OutputActive
			c.status.RecordPaused = strings.Contains(strings.ToLower(d.OutputState), "paused")
			if !d.OutputActive && !c.status.RecordPaused {
				c.status.RecordTime = ""
			}
			c.mu.Unlock()
			changed = true
		}
	case "SceneListChanged":
		go c.refreshSceneList(context.Background())
	}
	if changed {
		c.notify()
	}
}

func (c *Client) handleResponse(raw json.RawMessage) {
	var resp struct {
		RequestID     string `json:"requestId"`
		RequestStatus struct {
			Result  bool   `json:"result"`
			Code    int    `json:"code"`
			Comment string `json:"comment"`
		} `json:"requestStatus"`
		ResponseData json.RawMessage `json:"responseData"`
	}
	if json.Unmarshal(raw, &resp) != nil {
		return
	}
	c.mu.Lock()
	ch := c.pending[resp.RequestID]
	delete(c.pending, resp.RequestID)
	c.mu.Unlock()
	if ch != nil {
		ch <- obsResponse{
			OK:   resp.RequestStatus.Result,
			Code: resp.RequestStatus.Code,
			Data: resp.ResponseData,
			Msg:  resp.RequestStatus.Comment,
		}
	}
}

func (c *Client) request(ctx context.Context, reqType string, reqData map[string]any) (obsResponse, error) {
	c.mu.RLock()
	conn := c.conn
	c.mu.RUnlock()
	if conn == nil {
		return obsResponse{}, errors.New("OBS chưa kết nối")
	}

	reqID := fmt.Sprintf("dh_%d", c.reqSeq.Add(1))
	ch := make(chan obsResponse, 1)
	c.mu.Lock()
	if c.conn != conn {
		c.mu.Unlock()
		return obsResponse{}, errors.New("OBS ngắt kết nối")
	}
	c.pending[reqID] = ch
	c.mu.Unlock()

	payload := map[string]any{
		"op": 6,
		"d": map[string]any{
			"requestType": reqType,
			"requestId":   reqID,
			"requestData": reqData,
		},
	}
	c.writeMu.Lock()
	err := conn.WriteJSON(payload)
	c.writeMu.Unlock()
	if err != nil {
		c.mu.Lock()
		delete(c.pending, reqID)
		c.mu.Unlock()
		return obsResponse{}, err
	}

	reqCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	select {
	case res, ok := <-ch:
		if !ok {
			return obsResponse{}, errors.New("OBS đã đóng kết nối")
		}
		return res, nil
	case <-reqCtx.Done():
		c.mu.Lock()
		delete(c.pending, reqID)
		c.mu.Unlock()
		return obsResponse{}, errors.New("OBS phản hồi quá thời gian")
	}
}

func (c *Client) refreshAllState(ctx context.Context) {
	c.refreshSceneList(ctx)
	c.refreshOutputStatus(ctx)
}

func (c *Client) refreshSceneList(ctx context.Context) {
	res, err := c.request(ctx, "GetSceneList", nil)
	if err != nil || !res.OK {
		return
	}
	var d struct {
		CurrentProgramSceneName string `json:"currentProgramSceneName"`
		Scenes                  []struct {
			SceneName string `json:"sceneName"`
		} `json:"scenes"`
	}
	if json.Unmarshal(res.Data, &d) != nil {
		return
	}
	names := make([]string, 0, len(d.Scenes))
	for i := len(d.Scenes) - 1; i >= 0; i-- {
		names = append(names, d.Scenes[i].SceneName)
	}
	c.mu.Lock()
	c.status.Scene = d.CurrentProgramSceneName
	c.status.Scenes = names
	c.mu.Unlock()
	c.notify()
}

func (c *Client) refreshOutputStatus(ctx context.Context) {
	if res, err := c.request(ctx, "GetStreamStatus", nil); err == nil && res.OK {
		var d struct {
			OutputActive   bool   `json:"outputActive"`
			OutputTimecode string `json:"outputTimecode"`
		}
		if json.Unmarshal(res.Data, &d) == nil {
			c.mu.Lock()
			c.status.Streaming = d.OutputActive
			c.status.StreamTime = trimTimecode(d.OutputTimecode)
			c.mu.Unlock()
		}
	}
	if res, err := c.request(ctx, "GetRecordStatus", nil); err == nil && res.OK {
		var d struct {
			OutputActive   bool   `json:"outputActive"`
			OutputPaused   bool   `json:"outputPaused"`
			OutputTimecode string `json:"outputTimecode"`
		}
		if json.Unmarshal(res.Data, &d) == nil {
			c.mu.Lock()
			c.status.Recording = d.OutputActive
			c.status.RecordPaused = d.OutputPaused
			c.status.RecordTime = trimTimecode(d.OutputTimecode)
			c.mu.Unlock()
		}
	}
	c.notify()
}

// Execute runs an OBS Studio DeckHop action.
func (c *Client) Execute(ctx context.Context, act deck.ActionSpec) actions.Result {
	var (
		res obsResponse
		err error
	)
	switch act.Target {
	case "switch_scene":
		scene := strings.TrimSpace(act.Args)
		if scene == "" {
			return actions.Result{OK: false, Message: "chưa nhập tên OBS Scene"}
		}
		res, err = c.request(ctx, "SetCurrentProgramScene", map[string]any{"sceneName": scene})
	case "toggle_stream":
		res, err = c.request(ctx, "ToggleStream", nil)
	case "toggle_record":
		res, err = c.request(ctx, "ToggleRecord", nil)
	case "pause_record":
		res, err = c.request(ctx, "ToggleRecordPause", nil)
	case "save_replay":
		res, err = c.request(ctx, "SaveReplayBuffer", nil)
	case "toggle_mute":
		inp := strings.TrimSpace(act.Args)
		if inp == "" {
			return actions.Result{OK: false, Message: "chưa nhập tên nguồn âm thanh OBS"}
		}
		res, err = c.request(ctx, "ToggleInputMute", map[string]any{"inputName": inp})
	case "toggle_source":
		parts := strings.SplitN(act.Args, "|", 2)
		if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
			return actions.Result{OK: false, Message: "nhập dạng TenScene|TenSource"}
		}
		scene, source := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		idRes, idErr := c.request(ctx, "GetSceneItemId", map[string]any{"sceneName": scene, "sourceName": source})
		if idErr != nil || !idRes.OK {
			return actions.Result{OK: false, Message: "không tìm thấy Source trong Scene"}
		}
		var idData struct {
			SceneItemID int `json:"sceneItemId"`
		}
		_ = json.Unmarshal(idRes.Data, &idData)
		enRes, enErr := c.request(ctx, "GetSceneItemEnabled", map[string]any{"sceneName": scene, "sceneItemId": idData.SceneItemID})
		if enErr != nil || !enRes.OK {
			return actions.Result{OK: false, Message: "không đọc được trạng thái Source"}
		}
		var enData struct {
			SceneItemEnabled bool `json:"sceneItemEnabled"`
		}
		_ = json.Unmarshal(enRes.Data, &enData)
		res, err = c.request(ctx, "SetSceneItemEnabled", map[string]any{
			"sceneName":        scene,
			"sceneItemId":      idData.SceneItemID,
			"sceneItemEnabled": !enData.SceneItemEnabled,
		})
	default:
		return actions.Result{OK: false, Message: "lệnh OBS không hợp lệ"}
	}
	if err != nil {
		return actions.Result{OK: false, Message: err.Error()}
	}
	if !res.OK {
		msg := res.Msg
		if msg == "" {
			msg = fmt.Sprintf("OBS error %d", res.Code)
		}
		return actions.Result{OK: false, Message: msg}
	}
	go c.refreshAllState(context.Background())
	return actions.Result{OK: true}
}

// SetInputVolume sets an OBS audio input volume (0..100%) using cubic perceptual curve.
func (c *Client) SetInputVolume(ctx context.Context, inputName string, percent int) error {
	if strings.TrimSpace(inputName) == "" {
		return errors.New("chưa nhập tên nguồn âm thanh OBS")
	}
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	mul := math.Pow(float64(percent)/100.0, 2.0)
	res, err := c.request(ctx, "SetInputVolume", map[string]any{
		"inputName":      inputName,
		"inputVolumeMul": mul,
	})
	if err != nil {
		return err
	}
	if !res.OK {
		return fmt.Errorf("OBS error %d", res.Code)
	}
	return nil
}

func (c *Client) notify() {
	if c.onChange != nil {
		go c.onChange()
	}
}

func computeOBSAuth(password, salt, challenge string) string {
	s1 := sha256.Sum256([]byte(password + salt))
	secret := base64.StdEncoding.EncodeToString(s1[:])
	s2 := sha256.Sum256([]byte(secret + challenge))
	return base64.StdEncoding.EncodeToString(s2[:])
}

func trimTimecode(tc string) string {
	if idx := strings.IndexByte(tc, '.'); idx > 0 {
		return tc[:idx]
	}
	return tc
}
