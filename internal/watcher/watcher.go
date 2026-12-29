package watcher

import (
	"context"
	"strings"
	"sync"
	"time"

	"deckhop/internal/deck"
)

// MatchProfile finds the first profile whose comma-separated MatchProcess rules match procName.
func MatchProfile(profiles []deck.Profile, procName string) (string, bool) {
	norm := normalizeProc(procName)
	if norm == "" {
		return "", false
	}
	for _, p := range profiles {
		if strings.TrimSpace(p.MatchProcess) == "" {
			continue
		}
		for _, raw := range strings.Split(p.MatchProcess, ",") {
			rule := normalizeProc(raw)
			if rule == "" {
				continue
			}
			if rule == norm || rule+".exe" == norm || rule == norm+".exe" {
				return p.ID, true
			}
		}
	}
	return "", false
}

func normalizeProc(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	if idx := strings.LastIndexAny(s, `\/`); idx >= 0 {
		s = s[idx+1:]
	}
	return s
}

// DefaultProfileID returns the first profile without MatchProcess rules (or the first profile).
func DefaultProfileID(profiles []deck.Profile) string {
	for _, p := range profiles {
		if strings.TrimSpace(p.MatchProcess) == "" {
			return p.ID
		}
	}
	if len(profiles) > 0 {
		return profiles[0].ID
	}
	return ""
}

func hasProfile(profiles []deck.Profile, id string) bool {
	for _, p := range profiles {
		if p.ID == id {
			return true
		}
	}
	return false
}

// Service monitors the active desktop foreground application and switches profiles automatically.
type Service struct {
	enabledFn       func() bool
	autoReturnFn    func() bool
	activeProfileFn func() string
	profilesFn      func() []deck.Profile
	onSwitch        func(profileID, procName string)

	mu              sync.RWMutex
	activeProc      string
	lastRuleID      string
	autoSwitched    bool
	returnProfileID string
}

func New(
	enabledFn func() bool,
	autoReturnFn func() bool,
	activeProfileFn func() string,
	profilesFn func() []deck.Profile,
	onSwitch func(profileID, procName string),
) *Service {
	return &Service{
		enabledFn:       enabledFn,
		autoReturnFn:    autoReturnFn,
		activeProfileFn: activeProfileFn,
		profilesFn:      profilesFn,
		onSwitch:        onSwitch,
	}
}

func (s *Service) ActiveProcess() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.activeProc
}

// HandleProcess evaluates a single foreground process observation (exported for unit tests).
func (s *Service) HandleProcess(proc string) {
	if proc == "" {
		return
	}
	lower := strings.ToLower(proc)
	// Never fight the user while they are editing DeckHop Studio itself.
	if lower == "deckhop.exe" || lower == "deckhop.new.exe" {
		return
	}
	s.mu.Lock()
	changed := !strings.EqualFold(s.activeProc, proc)
	s.activeProc = proc
	s.mu.Unlock()

	if !changed || s.enabledFn == nil || !s.enabledFn() || s.profilesFn == nil {
		return
	}

	profiles := s.profilesFn()
	if profID, ok := MatchProfile(profiles, proc); ok {
		s.mu.Lock()
		if !s.autoSwitched {
			cur := ""
			if s.activeProfileFn != nil {
				cur = s.activeProfileFn()
			}
			if cur != "" && cur != profID && hasProfile(profiles, cur) {
				s.returnProfileID = cur
			} else {
				s.returnProfileID = DefaultProfileID(profiles)
			}
			s.autoSwitched = true
		}
		already := s.lastRuleID == profID
		s.lastRuleID = profID
		s.mu.Unlock()
		if !already && s.onSwitch != nil {
			s.onSwitch(profID, proc)
		}
		return
	}

	// Foreground process does not match any specialized profile.
	s.mu.Lock()
	wasAuto := s.autoSwitched
	retID := s.returnProfileID
	s.autoSwitched = false
	s.lastRuleID = ""
	s.returnProfileID = ""
	s.mu.Unlock()

	if !wasAuto || s.autoReturnFn == nil || !s.autoReturnFn() {
		return
	}
	if !hasProfile(profiles, retID) {
		retID = DefaultProfileID(profiles)
	}
	cur := ""
	if s.activeProfileFn != nil {
		cur = s.activeProfileFn()
	}
	if retID != "" && retID != cur && s.onSwitch != nil {
		s.onSwitch(retID, proc)
	}
}

// Run polls foreground process changes until ctx is cancelled.
func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(600 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.HandleProcess(ForegroundProcess())
		}
	}
}
