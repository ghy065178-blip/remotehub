package redact

import (
	"strings"
	"testing"
)

func TestRedactMapAndJSON(t *testing.T) {
	input := map[string]any{
		"device_id":    "dev-1",
		"pairing_pin":  "4829",
		"device_token": "tok_abc123",
		"nested": map[string]any{
			"api_secret": "s3cr3t",
			"public_key": "pk_xyz",
			"password":   "hunter2",
			"safe":       "ok",
		},
	}
	out := RedactMap(input)
	if out["pairing_pin"] != Mask || out["device_token"] != Mask {
		t.Fatalf("expected top-level secrets masked, got %#v", out)
	}
	nested := out["nested"].(map[string]any)
	if nested["api_secret"] != Mask || nested["public_key"] != Mask || nested["password"] != Mask {
		t.Fatalf("expected nested secrets masked, got %#v", nested)
	}
	if nested["safe"] != "ok" || out["device_id"] != "dev-1" {
		t.Fatalf("safe fields should remain intact: %#v", out)
	}

	raw := []byte(`{"pin":"9876","session_id":"s1","capability_token":"secret-tok"}`)
	redacted := string(RedactJSON(raw))
	if strings.Contains(redacted, "9876") || strings.Contains(redacted, "secret-tok") {
		t.Fatalf("secret leaked in redacted JSON: %s", redacted)
	}
	if !strings.Contains(redacted, "s1") {
		t.Fatalf("session_id missing from redacted JSON: %s", redacted)
	}
}

func TestRedactLine(t *testing.T) {
	line := "2026-12-02 POST /api/pin pin=4321 Authorization: Bearer tok12345 password=mysecret"
	redacted := RedactLine(line)
	for _, secret := range []string{"4321", "tok12345", "mysecret"} {
		if strings.Contains(redacted, secret) {
			t.Fatalf("secret %q leaked in line: %s", secret, redacted)
		}
	}
}
