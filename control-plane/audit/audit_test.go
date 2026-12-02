package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"remotehub/pkg/redact"
)

func TestAuditRedactsSecrets(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	l := NewLogger(path, func() time.Time { return time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC) })
	err := l.Record("session_paired", map[string]any{
		"session_id":   "s1",
		"device_id":    "d1",
		"adapter":      "moonlight",
		"network_path": "lan",
		"pairing_pin":  "7391",
		"device_token": "tok_secret_value",
	})
	if err != nil {
		t.Fatalf("record: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read audit: %v", err)
	}
	if strings.Contains(string(raw), "7391") || strings.Contains(string(raw), "tok_secret_value") {
		t.Fatalf("secret leaked into audit file: %s", string(raw))
	}
	entries, err := l.List(10)
	if err != nil || len(entries) != 1 || entries[0]["pairing_pin"] != redact.Mask {
		t.Fatalf("unexpected audit entries: %+v err=%v", entries, err)
	}
}
