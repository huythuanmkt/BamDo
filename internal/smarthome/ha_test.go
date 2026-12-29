package smarthome

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"deckhop/internal/deck"
)

func TestHomeAssistantRefreshAndToggle(t *testing.T) {
	calledPath := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/api/states" {
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"entity_id": "light.desk", "state": "on", "attributes": map[string]any{"friendly_name": "Desk Lamp"}},
			})
			return
		}
		calledPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()

	c := New(nil)
	c.Configure(true, srv.URL, "test-tok")
	c.Refresh(context.Background())

	ok, states := c.Snapshot()
	if !ok || states["light.desk"].State != "on" {
		t.Fatalf("unexpected states: ok=%v states=%+v", ok, states)
	}
	res := c.Execute(context.Background(), deck.ActionSpec{Kind: "ha", Target: "light.desk", Args: "toggle"})
	if !res.OK || calledPath != "/api/services/light/toggle" {
		t.Fatalf("unexpected execute result: %+v path=%q", res, calledPath)
	}
}
