package config

import (
	"path/filepath"
	"testing"
)

func TestStoreOpenSaveAndNormalize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	def := store.Get()
	if def.Language != "vi" || def.Port != DefaultPort || def.PomodoroWorkMin != 25 {
		t.Fatalf("unexpected default config: %+v", def)
	}

	err = store.Save(Settings{
		Language:         "invalid",
		Port:             80, // below 1024 -> normalized to default
		PomodoroWorkMin:  0,
		PomodoroBreakMin: 999,
		KeepPhoneAwake:   true,
	})
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	got := reopened.Get()
	if got.Language != "vi" || got.Port != DefaultPort || got.PomodoroWorkMin != 25 || got.PomodoroBreakMin != 5 {
		t.Fatalf("normalization failed: %+v", got)
	}
}
