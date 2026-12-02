package auth

import (
	"path/filepath"
	"testing"
	"time"

	"remotehub/pkg/model"
)

func TestTokenSigningExpiryAndTicketReplay(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	sec, err := LoadOrCreateSecret(filepath.Join(t.TempDir(), "hub.secret"))
	if err != nil {
		t.Fatalf("secret: %v", err)
	}
	tm := NewTokenManager(sec, func() time.Time { return now })

	tok, err := tm.Sign(Claims{
		Sub:       "dev-1",
		Role:      RoleCapability,
		DeviceID:  "dev-1",
		SessionID: "sess-1",
		Scope:     "prepare_session",
	}, time.Minute)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	c, err := tm.Verify(tok)
	if err != nil || c.DeviceID != "dev-1" || c.Scope != "prepare_session" {
		t.Fatalf("verify failed: %+v err=%v", c, err)
	}

	// Ticket store prevents replay
	ts := NewOneTimeTicketStore(func() time.Time { return now })
	if err := ts.Redeem(c.Nonce, c.Exp); err != nil {
		t.Fatalf("first redeem: %v", err)
	}
	if err := ts.Redeem(c.Nonce, c.Exp); err == nil || err.Error() != model.ErrTicketUsed {
		t.Fatalf("expected ticket_used on replay, got %v", err)
	}

	// Expiry
	now = now.Add(2 * time.Minute)
	if _, err := tm.Verify(tok); err == nil {
		t.Fatalf("expected expired token rejection")
	}
}

func TestUserStoreAndEnrollmentCode(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

	us, err := NewUserStore(filepath.Join(dir, "users.json"))
	if err != nil {
		t.Fatalf("user store: %v", err)
	}
	plain, err := us.AddUser("alice", RoleOperator)
	if err != nil {
		t.Fatalf("add user: %v", err)
	}
	if u, ok := us.VerifyToken(plain); !ok || u.Username != "alice" {
		t.Fatalf("verify user token failed: %+v %v", u, ok)
	}
	if _, ok := us.VerifyToken("wrong"); ok {
		t.Fatalf("wrong token must fail")
	}

	es, err := NewEnrollmentStore(filepath.Join(dir, "enroll.json"), func() time.Time { return now })
	if err != nil {
		t.Fatalf("enroll store: %v", err)
	}
	ec, err := es.Create("alice", 10*time.Minute)
	if err != nil {
		t.Fatalf("create code: %v", err)
	}
	if err := es.Redeem(ec.Code); err != nil {
		t.Fatalf("first redeem: %v", err)
	}
	if err := es.Redeem(ec.Code); err == nil {
		t.Fatalf("reusing enrollment code must fail")
	}
}
