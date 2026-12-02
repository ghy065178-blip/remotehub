package rustdesk

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"remotehub/pkg/model"
	"remotehub/tests/adapters/fakes"
)

func TestMain(m *testing.M) {
	fakes.MaybeRunFakeBinary()
	os.Exit(m.Run())
}

func TestLaunchSpecNeverIncludesPassword(t *testing.T) {
	args, err := LaunchSpec("987654321", false)
	if err != nil {
		t.Fatalf("launch spec: %v", err)
	}
	if !slices.Equal(args, []string{"--connect", "987654321"}) {
		t.Fatalf("unexpected args: %v", args)
	}
	for _, a := range args {
		if a == "--password" {
			t.Fatalf("must never include --password")
		}
	}

	argsReq, err := LaunchSpec("987654321", true)
	if err != nil {
		t.Fatalf("launch spec with approval: %v", err)
	}
	if !slices.Equal(argsReq, []string{"--connect", "987654321", "--request-approval"}) {
		t.Fatalf("unexpected args with requestApproval: %v", argsReq)
	}

	if _, err := LaunchSpec("bad peer; rm -rf /", false); err == nil {
		t.Fatalf("expected invalid peer_id error")
	}
}

func TestHostAdapterGetPeerIDFromFakeBinaryAndTOMLFallback(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("executable: %v", err)
	}

	h := &HostAdapter{
		BinaryOverride: exe,
		ExtraEnv:       []string{"REMOTEHUB_FAKE_MODE=rustdesk", "FAKE_PEER_ID=555666777"},
		IsProcessAlive: func() bool { return true },
	}
	st := h.Status(context.Background())
	if st.Installed != model.TriYes || !st.Online || st.PeerID != "555666777" {
		t.Fatalf("unexpected rustdesk status: %+v", st)
	}

	// Missing binary -> Installed=no
	missing := &HostAdapter{BinaryOverride: filepath.Join(t.TempDir(), "nonexistent")}
	if ms := missing.Status(context.Background()); ms.Installed != model.TriNo || ms.Online {
		t.Fatalf("expected TriNo when binary missing, got %+v", ms)
	}

	// TOML fallback
	tomlPath := filepath.Join(t.TempDir(), "RustDesk.toml")
	if err := os.WriteFile(tomlPath, []byte("rendezvous_server = 'x'\nid = '777888999'\n"), 0o600); err != nil {
		t.Fatalf("write toml: %v", err)
	}
	hToml := &HostAdapter{
		BinaryOverride: filepath.Join(t.TempDir(), "nonexistent-rustdesk"),
		ConfigOverride: tomlPath,
	}
	id, err := hToml.GetPeerID(context.Background())
	if err != nil || id != "777888999" {
		t.Fatalf("expected peer id from TOML, got %q err=%v", id, err)
	}
}
