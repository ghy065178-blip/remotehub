package probe

import (
	"os"
	"path/filepath"
	"testing"

	"remotehub/pkg/model"
)

func TestParseDarwinDisplaysFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "darwin_displays.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	got := ParseDarwinDisplaysJSON(raw)
	if len(got.Errors) != 0 {
		t.Fatalf("unexpected parse errors: %v", got.Errors)
	}
	if got.MaxWidth != 3456 || got.MaxHeight != 2234 || got.MaxFPS != 120 {
		t.Fatalf("unexpected dimensions/fps: %dx%d @ %d", got.MaxWidth, got.MaxHeight, got.MaxFPS)
	}
	if got.HardwareEncoder != model.TriYes || got.EncoderName != "videotoolbox (inferred)" {
		t.Fatalf("unexpected encoder: %s %s", got.HardwareEncoder, got.EncoderName)
	}
}

func TestParseWindowsVideoFixtureAndSoftwareFallback(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "windows_video.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	got := ParseWindowsVideoJSON(raw)
	if got.MaxWidth != 1920 || got.MaxHeight != 1080 || got.MaxFPS != 144 {
		t.Fatalf("unexpected win display: %+v", got)
	}
	if got.HardwareEncoder != model.TriYes || got.EncoderName != "nvenc (inferred)" {
		t.Fatalf("unexpected encoder: %s %s", got.HardwareEncoder, got.EncoderName)
	}

	sw := ParseWindowsVideoJSON([]byte(`[{"Name":"Microsoft Basic Display Adapter","CurrentHorizontalResolution":1920,"CurrentVerticalResolution":1080,"CurrentRefreshRate":60}]`))
	if sw.HardwareEncoder != model.TriNo {
		t.Fatalf("expected TriNo for software adapter, got %s", sw.HardwareEncoder)
	}

	// Unknown / empty refresh stays 0 (unknown)
	bad := ParseDarwinDisplaysJSON([]byte(`invalid json`))
	if bad.HardwareEncoder != model.TriUnknown || bad.MaxFPS != 0 || len(bad.Errors) == 0 {
		t.Fatalf("expected unknown on parse error, got %+v", bad)
	}
}

func TestClassifyAddresses(t *testing.T) {
	netInfo := ClassifyAddresses([]NetInterfaceAddr{
		{IfaceName: "lo0", IP: "127.0.0.1"},
		{IfaceName: "utun2", IP: "198.18.0.1"}, // Clash/Surge fake-ip must be ignored
		{IfaceName: "en0", IP: "192.168.1.50"},
		{IfaceName: "en0", IP: "fe80::1"},
		{IfaceName: "en0", IP: "2001:db8::50"},
		{IfaceName: "utun4", IP: "100.64.0.12"},
	}, nil)
	if !netInfo.LAN || !netInfo.IPv4 || !netInfo.IPv6 || !netInfo.WireGuard {
		t.Fatalf("expected all flags true, got %+v", netInfo)
	}
	if len(netInfo.Addresses) != 3 {
		t.Fatalf("expected 3 non-loopback/non-linklocal/non-fakeip addresses, got %+v", netInfo.Addresses)
	}
}
