package netdiag

import (
	"testing"

	"remotehub/pkg/model"
)

func TestBuildReportCrossNetworkPaths(t *testing.T) {
	// LAN only -> rustdesk_relay_only
	r1 := BuildReport(model.NetworkInfo{
		LAN:       true,
		Addresses: []model.Address{{IP: "192.168.1.5", Kind: "lan4"}},
	}, false, "", "")
	if r1.HighFPSCrossNetReady || r1.RecommendedCrossNetPath != "rustdesk_relay_only" {
		t.Fatalf("expected rustdesk_relay_only, got %+v", r1)
	}

	// Tailscale overlay -> tailscale_wireguard
	r2 := BuildReport(model.NetworkInfo{
		LAN:       true,
		WireGuard: true,
		Addresses: []model.Address{
			{IP: "192.168.1.5", Kind: "lan4"},
			{IP: "100.64.20.10", Kind: "wireguard"},
		},
	}, true, "Running", "100.64.20.10")
	if !r2.HighFPSCrossNetReady || r2.RecommendedCrossNetPath != "tailscale_wireguard" {
		t.Fatalf("expected tailscale_wireguard, got %+v", r2)
	}

	// Public IPv6 -> ipv6_direct
	r3 := BuildReport(model.NetworkInfo{
		IPv6:      true,
		Addresses: []model.Address{{IP: "240e:390::10", Kind: "ipv6"}},
	}, false, "", "")
	if !r3.HighFPSCrossNetReady || r3.RecommendedCrossNetPath != "ipv6_direct" {
		t.Fatalf("expected ipv6_direct, got %+v", r3)
	}
}
