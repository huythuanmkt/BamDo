package obs

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"deckhop/internal/deck"
)

func TestOBSAuthAndSceneSwitch(t *testing.T) {
	const (
		pass      = "secret123"
		salt      = "saltsalt"
		challenge = "chalchal"
	)
	wantAuth := computeOBSAuth(pass, salt, challenge)
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}

	switchedScene := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.WriteJSON(map[string]any{
			"op": 0,
			"d": map[string]any{
				"obsWebSocketVersion": "5.4.0",
				"rpcVersion":          1,
				"authentication":      map[string]string{"challenge": challenge, "salt": salt},
			},
		})
		_, raw, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var ident struct {
			Op int `json:"op"`
			D  struct {
				Auth string `json:"authentication"`
			} `json:"d"`
		}
		_ = json.Unmarshal(raw, &ident)
		if ident.Op != 1 || ident.D.Auth != wantAuth {
			return
		}
		_ = conn.WriteJSON(map[string]any{"op": 2, "d": map[string]any{"negotiatedRpcVersion": 1}})

		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var req struct {
				Op int `json:"op"`
				D  struct {
					RequestType string         `json:"requestType"`
					RequestID   string         `json:"requestId"`
					RequestData map[string]any `json:"requestData"`
				} `json:"d"`
			}
			_ = json.Unmarshal(msg, &req)
			data := map[string]any{}
			switch req.D.RequestType {
			case "GetSceneList":
				data = map[string]any{
					"currentProgramSceneName": "Main",
					"scenes":                  []map[string]string{{"sceneName": "BRB"}, {"sceneName": "Main"}},
				}
			case "SetCurrentProgramScene":
				switchedScene, _ = req.D.RequestData["sceneName"].(string)
			}
			_ = conn.WriteJSON(map[string]any{
				"op": 7,
				"d": map[string]any{
					"requestType":   req.D.RequestType,
					"requestId":     req.D.RequestID,
					"requestStatus": map[string]any{"result": true, "code": 100},
					"responseData":  data,
				},
			})
		}
	}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	client := New(nil)
	client.Configure(true, wsURL, pass)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go client.Run(ctx)

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if client.Status().Connected && client.Status().Scene == "Main" {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !client.Status().Connected {
		t.Fatal("expected OBS client connected")
	}

	res := client.Execute(ctx, deck.ActionSpec{Kind: "obs", Target: "switch_scene", Args: "BRB"})
	if !res.OK {
		t.Fatalf("switch_scene failed: %+v", res)
	}
	if switchedScene != "BRB" {
		t.Fatalf("got scene %q, want BRB", switchedScene)
	}
}
