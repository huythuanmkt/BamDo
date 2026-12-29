package aiquick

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

// Config holds AI Quick Action provider credentials & model selection.
type Config struct {
	Provider string // "gemini" or "openai"
	BaseURL  string // optional override (e.g. Ollama http://127.0.0.1:11434/v1)
	Model    string
	APIKey   string
}

// Service runs prompt transformations on the currently selected text on the PC.
type Service struct {
	platform   actions.Platform
	httpClient *http.Client
	mu         sync.RWMutex
	cfg        Config
}

func New(platform actions.Platform) *Service {
	return &Service{
		platform:   platform,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		cfg:        Config{Provider: "gemini", Model: "gemini-2.5-flash"},
	}
}

func (s *Service) Configure(cfg Config) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cfg.Provider != "openai" {
		cfg.Provider = "gemini"
	}
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	cfg.Model = strings.TrimSpace(cfg.Model)
	if cfg.Model == "" {
		if cfg.Provider == "openai" {
			cfg.Model = "gpt-4o-mini"
		} else {
			cfg.Model = "gemini-2.5-flash"
		}
	}
	cfg.APIKey = strings.TrimSpace(cfg.APIKey)
	s.cfg = cfg
}

// Execute copies selected PC text (Ctrl+C), asks the configured LLM to process it with act.Text,
// and writes/pastes the output back onto the PC.
func (s *Service) Execute(ctx context.Context, act deck.ActionSpec) actions.Result {
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()

	prompt := strings.TrimSpace(act.Text)
	if prompt == "" {
		return actions.Result{OK: false, Message: "chưa nhập câu lệnh AI Prompt"}
	}
	if cfg.APIKey == "" && cfg.BaseURL == "" {
		return actions.Result{OK: false, Message: "chưa nhập AI API Key trong Cài đặt"}
	}

	selected := ""
	if s.platform != nil {
		// Copy highlighted selection on the active window.
		if vks, err := actions.ParseCombo("Ctrl+C"); err == nil {
			_ = s.platform.SendHotkey(vks)
			time.Sleep(140 * time.Millisecond)
		}
		if clip, err := s.platform.ReadClipboard(); err == nil {
			selected = strings.TrimSpace(clip)
		}
	}

	out, err := s.complete(ctx, cfg, prompt, selected)
	if err != nil {
		return actions.Result{OK: false, Message: err.Error()}
	}
	out = strings.TrimSpace(out)
	if out == "" {
		return actions.Result{OK: false, Message: "AI không trả về nội dung"}
	}

	if s.platform != nil {
		if err := s.platform.TypeText(out, true); err != nil {
			return actions.Result{OK: false, Message: err.Error()}
		}
	}
	preview := out
	if len([]rune(preview)) > 70 {
		preview = string([]rune(preview)[:70]) + "…"
	}
	return actions.Result{OK: true, Message: preview}
}

func (s *Service) complete(ctx context.Context, cfg Config, instruction, inputText string) (string, error) {
	userMsg := instruction
	if inputText != "" {
		userMsg = instruction + "\n\n---\n" + inputText
	}
	if cfg.Provider == "openai" {
		return s.callOpenAI(ctx, cfg, userMsg)
	}
	return s.callGemini(ctx, cfg, userMsg)
}

func (s *Service) callGemini(ctx context.Context, cfg Config, userMsg string) (string, error) {
	base := cfg.BaseURL
	if base == "" {
		base = "https://generativelanguage.googleapis.com"
	}
	endpoint := fmt.Sprintf("%s/v1beta/models/%s:generateContent", base, cfg.Model)
	payload := map[string]any{
		"systemInstruction": map[string]any{
			"parts": []map[string]string{{"text": "Return only the transformed result cleanly without extra markdown fences unless requested."}},
		},
		"contents": []map[string]any{
			{"role": "user", "parts": []map[string]string{{"text": userMsg}}},
		},
	}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("x-goog-api-key", cfg.APIKey)
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("Gemini API HTTP %d", resp.StatusCode)
	}
	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("empty Gemini response")
	}
	return parsed.Candidates[0].Content.Parts[0].Text, nil
}

func (s *Service) callOpenAI(ctx context.Context, cfg Config, userMsg string) (string, error) {
	base := cfg.BaseURL
	if base == "" {
		base = "https://api.openai.com/v1"
	}
	endpoint := base + "/chat/completions"
	payload := map[string]any{
		"model": cfg.Model,
		"messages": []map[string]string{
			{"role": "system", "content": "Return only the transformed result cleanly without extra wrapper text."},
			{"role": "user", "content": userMsg},
		},
	}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("OpenAI API HTTP %d", resp.StatusCode)
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", errors.New("empty OpenAI response")
	}
	return parsed.Choices[0].Message.Content, nil
}
