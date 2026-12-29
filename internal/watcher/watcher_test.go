package watcher

import (
	"testing"

	"deckhop/internal/deck"
)

func TestMatchProfile(t *testing.T) {
	profiles := []deck.Profile{
		{ID: "general", Name: "General"},
		{ID: "coding", Name: "Coding", MatchProcess: "Code.exe, devenv.exe, goland64"},
		{ID: "stream", Name: "Stream", MatchProcess: "obs64.exe"},
	}

	if id, ok := MatchProfile(profiles, "code.exe"); !ok || id != "coding" {
		t.Fatalf("expected coding, got %q ok=%v", id, ok)
	}
	if id, ok := MatchProfile(profiles, `C:\Program Files\JetBrains\goland64.exe`); !ok || id != "coding" {
		t.Fatalf("expected coding for path match, got %q ok=%v", id, ok)
	}
	if id, ok := MatchProfile(profiles, "OBS64.EXE"); !ok || id != "stream" {
		t.Fatalf("expected stream, got %q ok=%v", id, ok)
	}
	if _, ok := MatchProfile(profiles, "notepad.exe"); ok {
		t.Fatal("expected no match for notepad.exe")
	}
}

func TestAutoSwitchAndAutoReturn(t *testing.T) {
	profiles := []deck.Profile{
		{ID: "general", Name: "General"},
		{ID: "premiere", Name: "Premiere Pro", MatchProcess: "Adobe Premiere Pro.exe"},
		{ID: "photoshop", Name: "Photoshop", MatchProcess: "Photoshop.exe"},
	}
	active := "general"
	var switched []string
	svc := New(
		func() bool { return true },
		func() bool { return true },
		func() string { return active },
		func() []deck.Profile { return profiles },
		func(id, _ string) {
			active = id
			switched = append(switched, id)
		},
	)

	// Unmatched app before any auto-switch does nothing
	svc.HandleProcess("explorer.exe")
	if len(switched) != 0 {
		t.Fatalf("unexpected switch on unmatched app: %v", switched)
	}

	// Open Premiere -> switches to premiere
	svc.HandleProcess("Adobe Premiere Pro.exe")
	// Editing DeckHop Studio itself should NOT trigger auto-return
	svc.HandleProcess("DeckHop.exe")
	// Switch directly to Photoshop -> switches to photoshop (keeps return=general)
	svc.HandleProcess("Photoshop.exe")
	// Leave to Explorer -> returns automatically to general
	svc.HandleProcess("explorer.exe")

	want := []string{"premiere", "photoshop", "general"}
	if len(switched) != len(want) {
		t.Fatalf("got switches %v, want %v", switched, want)
	}
	for i := range want {
		if switched[i] != want[i] {
			t.Fatalf("switch[%d]=%q, want %q (all=%v)", i, switched[i], want[i], switched)
		}
	}
}
