package deck

import "testing"

func TestAllProfileTemplatesAreValid(t *testing.T) {
	list := ListProfileTemplates()
	if len(list) < 7 {
		t.Fatalf("expected at least 7 profile templates, got %d", len(list))
	}

	cfg := DefaultConfig()
	ids := make([]string, 0, len(list))
	for _, tpl := range list {
		if tpl.MatchProcess == "" {
			t.Errorf("template %q should define MatchProcess for Auto-Switch", tpl.ID)
		}
		if tpl.TileCount < 15 {
			t.Errorf("template %q expected >= 15 tiles, got %d", tpl.ID, tpl.TileCount)
		}
		ids = append(ids, tpl.ID)
	}

	added, err := InstallTemplates(&cfg, ids)
	if err != nil {
		t.Fatalf("InstallTemplates failed: %v", err)
	}
	if len(added) != len(list) {
		t.Fatalf("installed %d templates, want %d", len(added), len(list))
	}
	if cfg.ActiveProfileID != added[len(added)-1].ID {
		t.Fatalf("expected active profile %q, got %q", added[len(added)-1].ID, cfg.ActiveProfileID)
	}

	// Re-installing Premiere creates a unique non-colliding copy
	dup, err := InstallTemplates(&cfg, []string{"premiere"})
	if err != nil {
		t.Fatalf("duplicate template install failed: %v", err)
	}
	if dup[0].ID == "tpl-premiere" {
		t.Fatalf("expected unique suffixed ID for second install, got %q", dup[0].ID)
	}
}
