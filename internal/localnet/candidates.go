package localnet

import (
	"net"
	"net/netip"
	"slices"
	"strings"
)

// Candidate describes an IPv4 network interface eligible for local or Tailscale pairing.
type Candidate struct {
	Name    string       `json:"name"`
	IP      netip.Addr   `json:"ip"`
	Subnet  netip.Prefix `json:"subnet"`
	Tailnet bool         `json:"tailnet"`
}

// Tailnet is the CGNAT range used by Tailscale.
var Tailnet = netip.MustParsePrefix("100.64.0.0/10")

func candidate(name string, prefix netip.Prefix) (Candidate, bool) {
	ip := prefix.Addr()
	switch {
	case !ip.Is4():
		return Candidate{}, false
	case ip.IsPrivate():
		return Candidate{Name: name, IP: ip, Subnet: prefix.Masked()}, true
	case Tailnet.Contains(ip) && strings.HasPrefix(strings.ToLower(name), "tailscale"):
		return Candidate{Name: name, IP: ip, Subnet: Tailnet, Tailnet: true}, true
	}
	return Candidate{}, false
}

// Candidates lists active private LAN and Tailscale IPv4 interfaces, preferring
// the default-route LAN interface first.
func Candidates() ([]Candidate, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	var networks []Candidate
	seen := make(map[netip.Addr]bool)
	for _, nic := range interfaces {
		if nic.Flags&net.FlagUp == 0 || nic.Flags&net.FlagLoopback != 0 {
			continue
		}
		addresses, err := nic.Addrs()
		if err != nil {
			continue
		}
		for _, address := range addresses {
			prefix, err := netip.ParsePrefix(address.String())
			network, ok := candidate(nic.Name, prefix)
			if err != nil || !ok || seen[network.IP] {
				continue
			}
			networks = append(networks, network)
			seen[network.IP] = true
		}
	}

	probe, err := net.DialUDP("udp4", nil, net.UDPAddrFromAddrPort(netip.MustParseAddrPort("192.0.2.1:9")))
	if err == nil {
		preferred := probe.LocalAddr().(*net.UDPAddr).AddrPort().Addr().Unmap()
		probe.Close()
		if index := slices.IndexFunc(networks, func(n Candidate) bool { return n.IP == preferred }); index > 0 {
			networks[0], networks[index] = networks[index], networks[0]
		}
	}

	slices.SortStableFunc(networks, func(a, b Candidate) int {
		switch {
		case a.Tailnet == b.Tailnet:
			return 0
		case a.Tailnet:
			return 1
		}
		return -1
	})
	return networks, nil
}
