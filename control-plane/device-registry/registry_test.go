package registry

import (
	"path/filepath"
	"testing"
	"time"

	"remotehub/pkg/model"
)

func TestRegistryLifecycleAndHeartbeatTTL(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	store := NewFileStore(filepath.Join(dir, "devices.json"))

	reg, err := New(store, func() time.Time { return now }, 30*time.Second)
	if err != nil {
		t.Fatalf("new registry: %v", err)
	}

	dev := model.DeviceRecord{
		DeviceID:     "hub-device-001",
		Name:         "LabPC",
		Platform:     "windows",
		AgentVersion: "0.1.0",
		RustDesk: model.RustDeskStatus{
			Installed: model.TriYes,
			PeerID:    "987654321",
			Online:    true,
		},
		Sunshine: model.SunshineStatus{
			Installed: model.TriYes,
			HostID:    "sun-1",
			Running:   false,
		},
		Capabilities: model.Capabilities{
			HardwareEncoder: model.TriYes,
			MaxFPS:          144,
		},
		Network: model.NetworkInfo{
			LAN: true,
		},
	}

	got, err := reg.Register(dev)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if !got.Online || !got.Modes[model.ModeSupport].Available || got.Modes[model.ModeHighFPS].Available {
		t.Fatalf("unexpected modes after register: %+v", got.Modes)
	}

	// Reload from disk and verify persistence
	reg2, err := New(NewFileStore(filepath.Join(dir, "devices.json")), func() time.Time { return now }, 30*time.Second)
	if err != nil {
		t.Fatalf("reload registry: %v", err)
	}
	got2, err := reg2.Get("hub-device-001", nil)
	if err != nil || !got2.Online {
		t.Fatalf("expected persisted online device, got %+v err=%v", got2, err)
	}

	// Advance clock past TTL -> offline
	now = now.Add(31 * time.Second)
	got3, err := reg.Get("hub-device-001", nil)
	if err != nil {
		t.Fatalf("get after ttl: %v", err)
	}
	if got3.Online || got3.Modes[model.ModeSupport].Available {
		t.Fatalf("expected device offline after TTL, got online=%v modes=%+v", got3.Online, got3.Modes)
	}

	// Heartbeat brings Sunshine online
	_, err = reg.Heartbeat("hub-device-001", HeartbeatInput{
		Online:   true,
		RustDesk: dev.RustDesk,
		Sunshine: model.SunshineStatus{Installed: model.TriYes, HostID: "sun-1", Running: true},
	})
	if err != nil {
		t.Fatalf("heartbeat: %v", err)
	}
	got4, _ := reg.Get("hub-device-001", nil)
	if !got4.Online || !got4.Modes[model.ModeHighFPS].Available {
		t.Fatalf("expected both modes available after heartbeat, got %+v", got4.Modes)
	}

	// Revoke
	revoked, err := reg.Revoke("hub-device-001")
	if err != nil || !revoked.Revoked || revoked.Online {
		t.Fatalf("expected revoked device, got %+v err=%v", revoked, err)
	}
	if _, err := reg.Heartbeat("hub-device-001", HeartbeatInput{}); err != ErrRevoked {
		t.Fatalf("expected ErrRevoked on heartbeat, got %v", err)
	}
	if _, err := reg.Register(dev); err != ErrRevoked {
		t.Fatalf("expected ErrRevoked on re-register, got %v", err)
	}
}
