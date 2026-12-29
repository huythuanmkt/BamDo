package localnet

import (
	"net/netip"
	"testing"
)

func TestCandidateFiltering(t *testing.T) {
	lan, ok := candidate("Wi-Fi", netip.MustParsePrefix("192.168.1.42/24"))
	if !ok || lan.Tailnet || lan.IP.String() != "192.168.1.42" {
		t.Fatalf("expected valid LAN candidate, got %+v ok=%v", lan, ok)
	}

	ts, ok := candidate("Tailscale", netip.MustParsePrefix("100.88.12.5/32"))
	if !ok || !ts.Tailnet {
		t.Fatalf("expected valid Tailscale candidate, got %+v ok=%v", ts, ok)
	}

	if _, ok := candidate("ISP-CGNAT", netip.MustParsePrefix("100.88.12.5/32")); ok {
		t.Fatal("non-Tailscale CGNAT interface should be rejected")
	}

	if _, ok := candidate("Public", netip.MustParsePrefix("8.8.8.8/32")); ok {
		t.Fatal("public IPv4 should be rejected")
	}
}
