package common

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"remotehub/pkg/memtransport"
	"remotehub/pkg/model"
)

func TestLeaseManagerLifecycleAndExternalBusy(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	stateFile := filepath.Join(t.TempDir(), "state.json")
	lm, err := NewLeaseManager(stateFile, func() time.Time { return now })
	if err != nil {
		t.Fatalf("new lease manager: %v", err)
	}

	// Acquire high_fps lease -> pending
	l1, err := lm.Acquire("display-1", "sess-1", model.ModeHighFPS, time.Minute)
	if err != nil || l1.State != model.LeaseStatePending {
		t.Fatalf("expected pending lease, got %+v err=%v", l1, err)
	}

	// Second session must fail with display_busy
	if _, err := lm.Acquire("display-1", "sess-2", model.ModeSupport, time.Minute); err == nil || !strings.Contains(err.Error(), model.ErrDisplayBusy) {
		t.Fatalf("expected display_busy, got %v", err)
	}

	// Confirm -> held
	l1, err = lm.Confirm(l1.LeaseID, 5*time.Minute)
	if err != nil || l1.State != model.LeaseStateHeld {
		t.Fatalf("expected held lease, got %+v err=%v", l1, err)
	}

	// Reload from disk while still valid
	lm2, err := NewLeaseManager(stateFile, func() time.Time { return now.Add(time.Minute) })
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if active := lm2.ActiveLeases(); len(active) != 1 || active[0].LeaseID != l1.LeaseID {
		t.Fatalf("expected persisted lease after reload, got %+v", active)
	}

	// Reload after expiry drops expired lease
	lm3, err := NewLeaseManager(stateFile, func() time.Time { return now.Add(10 * time.Minute) })
	if err != nil {
		t.Fatalf("reload expired: %v", err)
	}
	if active := lm3.ActiveLeases(); len(active) != 0 {
		t.Fatalf("expected expired lease dropped on reload, got %+v", active)
	}

	// ExternalBusy blocks support session when Sunshine streaming
	lm3.ExternalBusy = func(displayID string) (bool, string) {
		return true, "sunshine_streaming"
	}
	if _, err := lm3.Acquire("display-1", "sess-3", model.ModeSupport, time.Minute); err == nil || !strings.Contains(err.Error(), model.ErrDisplayBusy) {
		t.Fatalf("expected display_busy from ExternalBusy, got %v", err)
	}
}

func TestAutoApproveGuardAndPromptText(t *testing.T) {
	t.Setenv("REMOTEHUB_DEV", "")
	if _, err := NewAutoApproveConfirmer(); err == nil {
		t.Fatalf("expected error when REMOTEHUB_DEV is not 1")
	}

	t.Setenv("REMOTEHUB_DEV", "1")
	c, err := NewAutoApproveConfirmer()
	if err != nil {
		t.Fatalf("unexpected error with REMOTEHUB_DEV=1: %v", err)
	}
	ok, err := c.Confirm(context.Background(), SessionPrompt{
		SessionID:      "s1",
		ControllerName: "MacBookPro",
		Mode:           model.ModeHighFPS,
		Permissions:    model.Permissions{View: true, Input: true},
	})
	if err != nil || !ok {
		t.Fatalf("expected auto-approve true, got %v %v", ok, err)
	}

	text := FormatPromptText(SessionPrompt{
		ControllerName: "OfficePC",
		Mode:           model.ModeSupport,
		Permissions:    model.Permissions{View: true, Input: true, Clipboard: true},
	})
	if !strings.Contains(text, "OfficePC") || !strings.Contains(text, model.ModeSupport) || !strings.Contains(text, "剪贴板") {
		t.Fatalf("prompt missing required fields: %s", text)
	}
}

func TestIPCAuthAndRevoke(t *testing.T) {
	tokPath := filepath.Join(t.TempDir(), "ipc.token")
	tok, err := LoadOrCreateIPCToken(tokPath)
	if err != nil || tok == "" {
		t.Fatalf("load/create ipc token: %v", err)
	}
	revokedID := ""
	h := NewIPCHandler(tok, func() map[string]any {
		return map[string]any{"ok": true}
	}, func(id string) error {
		revokedID = id
		return nil
	})
	client := memtransport.NewClient(h)

	// Unauthenticated -> 401
	resp, err := client.Get("http://ipc.local/local/status")
	if err != nil {
		t.Fatalf("get unauth: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}

	// Authenticated revoke -> 200
	req, _ := http.NewRequest(http.MethodPost, "http://ipc.local/local/sessions/sess-99/revoke", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp2, err := client.Do(req)
	if err != nil {
		t.Fatalf("post revoke: %v", err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK || revokedID != "sess-99" {
		t.Fatalf("expected 200 and revokedID=sess-99, got %d %s", resp2.StatusCode, revokedID)
	}
}
