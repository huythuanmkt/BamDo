package updater

import "testing"

func TestIsNewer(t *testing.T) {
	if !IsNewer("2.0.0", "2.1.0") {
		t.Fatal("expected 2.1.0 > 2.0.0")
	}
	if !IsNewer("1.9.5", "v2.0.0") {
		t.Fatal("expected v2.0.0 > 1.9.5")
	}
	if IsNewer("2.0.0", "2.0.0") || IsNewer("2.1.0", "2.0.9") {
		t.Fatal("expected false for equal/older version")
	}
}
