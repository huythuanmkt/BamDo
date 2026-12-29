package smarthome

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"deckhop/internal/actions"
	"deckhop/internal/deck"
)

// EntityState summarizes a Home Assistant entity for live tile rendering.
type EntityState struct {
	EntityID string `json:"entityId"`
	State    string `json:"state"`
	Name     string `json:"name,omitempty"`
}

// Client connects to a Home Assistant instance using a Long-Lived Access Token.
type Client struct {
	httpClient *http.Client
	onChange   func()

	mu      sync.RWMutex
	enabled bool
	baseURL string
	token   string
	ok      bool
	states  map[string]EntityState
}

func New(onChange func()) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 6 * time.Second},
		onChange:   onChange,
		states:     make(map[string]EntityState),
	}
}

func (c *Client) Configure(enabled bool, baseURL, token string) {
	c.mu.Lock()
	c.enabled = enabled && strings.TrimSpace(baseURL) != "" && strings.TrimSpace(token) != ""
	c.baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	c.token = strings.TrimSpace(token)
	if !c.enabled {
		c.ok = false
		c.states = make(map[string]EntityState)
	}
	en := c.enabled
	c.mu.Unlock()
	if en {
		go c.Refresh(context.Background())
	}
}

func (c *Client) Snapshot() (bool, map[string]EntityState) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	cp := make(map[string]EntityState, len(c.states))
	for k, v := range c.states {
		cp[k] = v
	}
	return c.ok, cp
}

// Run polls Home Assistant entity states periodically while enabled.
func (c *Client) Run(ctx context.Context) {
	ticker := time.NewTicker(8 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.Refresh(ctx)
		}
	}
}

func (c *Client) Refresh(ctx context.Context) {
	c.mu.RLock()
	en, base, tok := c.enabled, c.baseURL, c.token
	c.mu.RUnlock()
	if !en {
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/states", nil)
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.mu.Lock()
		c.ok = false
		c.mu.Unlock()
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		c.mu.Lock()
		c.ok = false
		c.mu.Unlock()
		return
	}
	var list []struct {
		EntityID   string         `json:"entity_id"`
		State      string         `json:"state"`
		Attributes map[string]any `json:"attributes"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&list) != nil {
		return
	}
	next := make(map[string]EntityState, len(list))
	for _, item := range list {
		// Keep interactive smart-home domains compact in telemetry snapshot
		dom, _, _ := strings.Cut(item.EntityID, ".")
		switch dom {
		case "light", "switch", "fan", "climate", "cover", "script", "scene", "input_boolean", "media_player", "lock":
			name, _ := item.Attributes["friendly_name"].(string)
			next[item.EntityID] = EntityState{EntityID: item.EntityID, State: item.State, Name: name}
		}
	}
	c.mu.Lock()
	c.ok = true
	c.states = next
	c.mu.Unlock()
	if c.onChange != nil {
		go c.onChange()
	}
}

// Execute calls a Home Assistant service (toggle, turn_on, turn_off, or domain.service) on entity_id.
func (c *Client) Execute(ctx context.Context, act deck.ActionSpec) actions.Result {
	c.mu.RLock()
	en, base, tok := c.enabled, c.baseURL, c.token
	c.mu.RUnlock()
	if !en {
		return actions.Result{OK: false, Message: "Home Assistant chưa được cấu hình trong Cài đặt"}
	}
	entityID := strings.TrimSpace(act.Target)
	if entityID == "" {
		return actions.Result{OK: false, Message: "thiếu entity_id Home Assistant"}
	}
	domain, _, ok := strings.Cut(entityID, ".")
	if !ok || domain == "" {
		return actions.Result{OK: false, Message: "entity_id phải có dạng domain.name (VD: light.desk)"}
	}
	service := strings.TrimSpace(act.Args)
	if service == "" {
		service = "toggle"
	}
	if domain == "scene" || domain == "script" {
		service = "turn_on"
	}
	if d, s, hasDot := strings.Cut(service, "."); hasDot && d != "" && s != "" {
		domain, service = d, s
	}

	body, _ := json.Marshal(map[string]any{"entity_id": entityID})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/api/services/%s/%s", base, domain, service), bytes.NewReader(body))
	if err != nil {
		return actions.Result{OK: false, Message: err.Error()}
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return actions.Result{OK: false, Message: err.Error()}
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode >= 400 {
		return actions.Result{OK: false, Message: fmt.Sprintf("Home Assistant HTTP %d", resp.StatusCode)}
	}
	go c.Refresh(context.Background())
	return actions.Result{OK: true, Message: entityID}
}

var ErrNotConfigured = errors.New("home assistant not configured")
