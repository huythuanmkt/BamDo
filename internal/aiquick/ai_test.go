package aiquick

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"deckhop/internal/actions"
	"deckhop/internal/deck"
)

type stubPlatform struct {
	clip   string
	pasted string
}

func (s *stubPlatform) SendHotkey([]uint16) error { return nil }
func (s *stubPlatform) TypeText(t string, _ bool) error {
	s.pasted = t
	return nil
}
func (s *stubPlatform) ReadClipboard() (string, error) { return s.clip, nil }
func (s *stubPlatform) LaunchApp(string, string, string) error { return nil }
func (s *stubPlatform) OpenURL(string) error { return nil }
func (s *stubPlatform) RunScript(context.Context, string, string, string, bool) (string, error) {
	return "", nil
}
func (s *stubPlatform) MediaAction(string, int) (actions.MediaStatus, error) {
	return actions.MediaStatus{}, nil
}
func (s *stubPlatform) MicAction(string) (bool, bool)           { return false, false }
func (s *stubPlatform) SystemAction(string) error               { return nil }
func (s *stubPlatform) WindowAction(string, string, string) (string, error) { return "", nil }
func (s *stubPlatform) ReadAudio() (actions.MediaStatus, bool)  { return actions.MediaStatus{}, false }
func (s *stubPlatform) ReadMic() (bool, bool)                   { return false, false }
func (s *stubPlatform) ReadNowPlaying() actions.NowPlaying      { return actions.NowPlaying{} }

func TestAIQuickGeminiAndOpenAI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-goog-api-key") == "gem-key" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"candidates": []map[string]any{
					{"content": map[string]any{"parts": []map[string]string{{"text": "Hello translated"}}}},
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"content": "Concise summary"}},
			},
		})
	}))
	defer srv.Close()

	mp := &stubPlatform{clip: "Xin chao"}
	svc := New(mp)
	svc.Configure(Config{Provider: "gemini", BaseURL: srv.URL, Model: "gemini-2.5-flash", APIKey: "gem-key"})
	res := svc.Execute(context.Background(), deck.ActionSpec{Kind: "ai_quick", Text: "Translate to English"})
	if !res.OK || mp.pasted != "Hello translated" {
		t.Fatalf("gemini failed: %+v pasted=%q", res, mp.pasted)
	}

	svc.Configure(Config{Provider: "openai", BaseURL: srv.URL, Model: "gpt-4o-mini", APIKey: "oa-key"})
	res = svc.Execute(context.Background(), deck.ActionSpec{Kind: "ai_quick", Text: "Summarize"})
	if !res.OK || mp.pasted != "Concise summary" {
		t.Fatalf("openai failed: %+v pasted=%q", res, mp.pasted)
	}
}
