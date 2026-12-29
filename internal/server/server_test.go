package server

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"deckhop/internal/actions"
	"deckhop/internal/deck"
	"deckhop/internal/telemetry"
)

type mockPlatform struct {
	micMuted bool
	calls    []string
}

func (m *mockPlatform) SendHotkey([]uint16) error                      { m.calls = append(m.calls, "hotkey"); return nil }
func (m *mockPlatform) TypeText(string, bool) error                    { m.calls = append(m.calls, "text"); return nil }
func (m *mockPlatform) ReadClipboard() (string, error)                 { return "", nil }
func (m *mockPlatform) LaunchApp(string, string, string) error         { m.calls = append(m.calls, "app"); return nil }
func (m *mockPlatform) OpenURL(string) error                           { m.calls = append(m.calls, "url"); return nil }
func (m *mockPlatform) RunScript(context.Context, string, string, string, bool) (string, error) {
	return "ok", nil
}
func (m *mockPlatform) MediaAction(string, int) (actions.MediaStatus, error) {
	return actions.MediaStatus{Volume: 65}, nil
}
func (m *mockPlatform) MicAction(mode string) (bool, bool) {
	m.micMuted = !m.micMuted
	m.calls = append(m.calls, "mic")
	return m.micMuted, true
}
func (m *mockPlatform) SystemAction(string) error              { return nil }
func (m *mockPlatform) WindowAction(string, string, string) (string, error) { return "", nil }
func (m *mockPlatform) ReadAudio() (actions.MediaStatus, bool) { return actions.MediaStatus{Volume: 65}, true }
func (m *mockPlatform) ReadMic() (bool, bool)                  { return m.micMuted, true }
func (m *mockPlatform) ReadNowPlaying() actions.NowPlaying     { return actions.NowPlaying{Title: "Lofi Beats"} }

func newTestServer(t *testing.T) (*Server, *mockPlatform, *deck.Store) {
	t.Helper()
	dir := t.TempDir()
	deckStore, err := deck.Open(filepath.Join(dir, "deck.json"))
	if err != nil {
		t.Fatal(err)
	}
	mp := &mockPlatform{}
	runner := actions.NewRunner(mp)
	tel := telemetry.New(mp, 25, 5)
	runner.SetPomodoroHandler(tel.HandlePomodoro)
	rem, err := OpenRemembered(filepath.Join(dir, "devices.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv, err := Start(Options{
		HostName:   "TestPC",
		Deck:       deckStore,
		Runner:     runner,
		Telemetry:  tel,
		Remembered: rem,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.Close() })
	return srv, mp, deckStore
}

func TestPairingLockoutAndEd25519Reconnect(t *testing.T) {
	srv, _, _ := newTestServer(t)
	pair, err := srv.CreatePairing(AccessFull)
	if err != nil {
		t.Fatal(err)
	}

	// 5 wrong typed attempts invalidate the pairing code
	for i := range MaxTypedCodeTries {
		body, _ := json.Marshal(map[string]string{"code": "000000"})
		req := httptest.NewRequest(http.MethodPost, "/api/pair/code", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		want := http.StatusUnauthorized
		if i == MaxTypedCodeTries-1 {
			want = http.StatusTooManyRequests
		}
		if rec.Code != want {
			t.Fatalf("attempt %d: got %d, want %d", i+1, rec.Code, want)
		}
	}
	if srv.CurrentPairing() != nil {
		t.Fatal("expected pairing to be invalidated after 5 wrong tries")
	}

	// Valid pairing with Ed25519 key
	pair, _ = srv.CreatePairing(AccessFull)
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64 := base64.StdEncoding.EncodeToString(pub)

	body, _ := json.Marshal(map[string]string{
		"code":       pair.Digits,
		"pubKey":     pubB64,
		"deviceName": "iPhone Test",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/pair/code", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("valid pair failed: %d %s", rec.Code, rec.Body.String())
	}

	// Reconnect using Ed25519 challenge-response
	chBody, _ := json.Marshal(map[string]string{"pubKey": pubB64})
	chReq := httptest.NewRequest(http.MethodPost, "/api/auth/challenge", bytes.NewReader(chBody))
	chRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(chRec, chReq)
	if chRec.Code != http.StatusOK {
		t.Fatalf("challenge failed: %d", chRec.Code)
	}
	var chResp struct {
		Nonce string `json:"nonce"`
	}
	_ = json.Unmarshal(chRec.Body.Bytes(), &chResp)

	sig := ed25519.Sign(priv, []byte(challengeContext+chResp.Nonce))
	vBody, _ := json.Marshal(map[string]string{
		"pubKey":    pubB64,
		"nonce":     chResp.Nonce,
		"signature": base64.StdEncoding.EncodeToString(sig),
	})
	vReq := httptest.NewRequest(http.MethodPost, "/api/auth/verify", bytes.NewReader(vBody))
	vRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(vRec, vReq)
	if vRec.Code != http.StatusOK {
		t.Fatalf("verify failed: %d %s", vRec.Code, vRec.Body.String())
	}
}

func TestWebSocketTriggerAndDeckBroadcast(t *testing.T) {
	srv, mp, deckStore := newTestServer(t)
	deckStore.Subscribe(srv.BroadcastDeck)

	pair, _ := srv.CreatePairing(AccessFull)
	resp, err := http.Post("http://"+srv.Address()+"/api/pair/token", "application/json",
		strings.NewReader(`{"token":"`+pair.Token+`","deviceName":"iPad"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var paired struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&paired)

	wsURL := "ws://" + srv.Address() + "/api/ws"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("ws dial failed: %v", err)
	}
	defer conn.Close()

	// Send auth frame
	if err := conn.WriteJSON(map[string]any{"type": "auth", "token": paired.Token}); err != nil {
		t.Fatal(err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var hello map[string]any
	if err := conn.ReadJSON(&hello); err != nil || hello["type"] != "hello" {
		t.Fatalf("expected hello, got %v (err=%v)", hello, err)
	}

	// Trigger mic toggle tile with sequence 1 (twice to verify idempotency)
	_ = conn.WriteJSON(map[string]any{"type": "trigger", "profileId": "general", "tileId": "c2-mic", "sequence": 1})
	var res1 map[string]any
	if err := conn.ReadJSON(&res1); err != nil || res1["type"] != "action_result" {
		t.Fatalf("expected action_result, got %v (err=%v)", res1, err)
	}
	_ = conn.WriteJSON(map[string]any{"type": "trigger", "profileId": "general", "tileId": "c2-mic", "sequence": 1})
	var res2 map[string]any
	if err := conn.ReadJSON(&res2); err != nil {
		t.Fatal(err)
	}
	if len(mp.calls) != 1 {
		t.Fatalf("expected idempotent execution (1 call), got %d", len(mp.calls))
	}

	// Trigger profile update from PC side and confirm live broadcast
	if _, err := deckStore.SetActiveProfile("coding"); err != nil {
		t.Fatal(err)
	}
	var broadcast map[string]any
	if err := conn.ReadJSON(&broadcast); err != nil || broadcast["type"] != "deck" {
		t.Fatalf("expected deck broadcast, got %v (err=%v)", broadcast, err)
	}
}
