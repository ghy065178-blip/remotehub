package model

import (
	"slices"
	"testing"
)

func baseHealthyDevice() DeviceRecord {
	return DeviceRecord{
		DeviceID: "hub-dev-1",
		Name:     "WinStation",
		Platform: "windows",
		Online:   true,
		RustDesk: RustDeskStatus{
			Installed: TriYes,
			PeerID:    "123456789",
			Online:    true,
		},
		Sunshine: SunshineStatus{
			Installed: TriYes,
			HostID:    "SUNSHINE-HOST-UUID",
			Running:   true,
		},
		Capabilities: Capabilities{
			HardwareEncoder: TriYes,
			EncoderName:     "nvenc",
			MaxWidth:        1920,
			MaxHeight:       1080,
			MaxFPS:          144,
		},
		Network: NetworkInfo{
			LAN:  true,
			IPv4: true,
			Addresses: []Address{
				{IP: "192.168.10.20", Kind: "lan4"},
			},
		},
	}
}

func TestEvaluateModes_RustDeskOnlineSunshineOffline(t *testing.T) {
	d := baseHealthyDevice()
	d.Sunshine.Running = false

	modes := EvaluateModes(d, nil)
	if !modes[ModeSupport].Available {
		t.Fatalf("expected support mode available, got reasons=%v", modes[ModeSupport].Reasons)
	}
	if modes[ModeHighFPS].Available {
		t.Fatalf("expected high_fps mode unavailable when sunshine offline")
	}
	if !slices.Contains(modes[ModeHighFPS].Reasons, ErrUpstreamNotRunning) {
		t.Fatalf("expected reason %q, got %v", ErrUpstreamNotRunning, modes[ModeHighFPS].Reasons)
	}
}

func TestEvaluateModes_SoftwareFallbackAndUnknowns(t *testing.T) {
	d := baseHealthyDevice()
	d.Capabilities.HardwareEncoder = TriNo
	modes := EvaluateModes(d, &ModeRequest{RequestedFPS: 120})
	if !modes[ModeHighFPS].Available {
		t.Fatalf("expected software fallback to remain available, reasons=%v", modes[ModeHighFPS].Reasons)
	}
	if !slices.Contains(modes[ModeHighFPS].Warnings, "software_encoder_fallback") {
		t.Fatalf("expected software_encoder_fallback warning, got %v", modes[ModeHighFPS].Warnings)
	}

	d.Capabilities.HardwareEncoder = TriUnknown
	d.Capabilities.MaxFPS = 0
	modes = EvaluateModes(d, &ModeRequest{RequestedFPS: 60})
	if modes[ModeHighFPS].Available {
		t.Fatalf("expected unavailable when encoder and refresh unknown")
	}
	if !slices.Contains(modes[ModeHighFPS].Reasons, ErrEncoderUnknown) {
		t.Fatalf("expected %q, got %v", ErrEncoderUnknown, modes[ModeHighFPS].Reasons)
	}
	if !slices.Contains(modes[ModeHighFPS].Reasons, ErrRefreshUnknown) {
		t.Fatalf("expected %q, got %v", ErrRefreshUnknown, modes[ModeHighFPS].Reasons)
	}
}

func TestEvaluateModes_RefreshInsufficientAndRevoked(t *testing.T) {
	d := baseHealthyDevice()
	d.Capabilities.MaxFPS = 60
	modes := EvaluateModes(d, &ModeRequest{RequestedFPS: 144})
	if modes[ModeHighFPS].Available || !slices.Contains(modes[ModeHighFPS].Reasons, ErrDisplayRefreshInsufficient) {
		t.Fatalf("expected %q, got %+v", ErrDisplayRefreshInsufficient, modes[ModeHighFPS])
	}

	d.Revoked = true
	modes = EvaluateModes(d, nil)
	if modes[ModeSupport].Available || modes[ModeHighFPS].Available {
		t.Fatalf("revoked device must have both modes unavailable")
	}
	if !slices.Contains(modes[ModeSupport].Reasons, ErrDeviceRevoked) {
		t.Fatalf("expected %q on support, got %v", ErrDeviceRevoked, modes[ModeSupport].Reasons)
	}
}

func TestSelectPath_PriorityAndNeverHBBR(t *testing.T) {
	ctrl := []Address{
		{IP: "192.168.1.5", Kind: "lan4"},
		{IP: "2001:db8::10", Kind: "ipv6"},
		{IP: "100.64.0.2", Kind: "wireguard"},
	}
	dev := []Address{
		{IP: "198.51.100.77", Kind: "lan4"}, // pretend someone put hbbr IP in device addresses
		{IP: "100.64.0.9", Kind: "wireguard"},
		{IP: "2001:db8::20", Kind: "ipv6"},
		{IP: "192.168.1.42", Kind: "lan4"},
	}
	forbidden := []string{"198.51.100.77:21117", "192.168.1.42"}

	// Even though 192.168.1.42 is LAN, it is forbidden (e.g. an hbbr host), so it must fall through to IPv6!
	path, host, err := SelectPath(ctrl, dev, forbidden)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if path != PathIPv6 || host != "2001:db8::20" {
		t.Fatalf("expected ipv6 2001:db8::20, got %s %s", path, host)
	}

	// Only hbbr IP left -> must fail with no_direct_path
	_, _, err = SelectPath(
		[]Address{{IP: "198.51.100.1", Kind: "lan4"}},
		[]Address{{IP: "198.51.100.77", Kind: "lan4"}},
		[]string{"198.51.100.77"},
	)
	if err == nil || err.Error() != ErrNoDirectPath {
		t.Fatalf("expected %q, got %v", ErrNoDirectPath, err)
	}

	// WireGuard fallback: must prefer IPv4 (100.x.x.x) over IPv6 ULA (fd7a::) even if IPv6 appears first
	path, host, err = SelectPath(
		[]Address{
			{IP: "fd7a:115c:a1e0::652a:9a37", Kind: "wireguard"},
			{IP: "100.64.0.2", Kind: "wireguard"},
		},
		[]Address{
			{IP: "fd7a:115c:a1e0::d001:5ef7", Kind: "wireguard"},
			{IP: "100.64.0.9", Kind: "wireguard"},
		},
		[]string{"198.51.100.77"},
	)
	if err != nil || path != PathWireGuard || host != "100.64.0.9" {
		t.Fatalf("expected wireguard IPv4 100.64.0.9, got path=%s host=%s err=%v", path, host, err)
	}
}
