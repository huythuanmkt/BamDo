package audio

import "testing"

func TestClampPercent(t *testing.T) {
	if ClampPercent(-10) != 0 || ClampPercent(55) != 55 || ClampPercent(180) != 100 {
		t.Fatal("ClampPercent out of bounds")
	}
}
