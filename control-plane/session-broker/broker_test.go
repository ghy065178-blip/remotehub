package broker

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"remotehub/control-plane/audit"
	"remotehub/control-plane/auth"
	"remotehub/control-plane/device-registry"
	"remotehub/pkg/hubclient"
	"remotehub/pkg/model"
)

func TestStateMachineTransitions(t *testing.T) {
	s := model.SessionRecord{State: model.SessionStateNew}
	if err := Transition(&s, model.SessionStateActive); err == nil || err.Error() != model.ErrInvalidTransition {
		t.Fatalf("expected invalid_transition from new->active, got %v", err)
	}
	for _, next := range []string{
		model.SessionStatePreparing,
		model.SessionStateAwaitingTargetConfirmation,
		model.SessionStateApproved,
		model.SessionStateActive,
		model.SessionStateEnding,
		model.SessionStateEnded,
	} {
		if err := Transition(&s, next); err != nil {
			t.Fatalf("expected transition to %s to succeed: %v", next, err)
		}
	}
	if err := Transition(&s, model.SessionStateActive); err == nil {
		t.Fatalf("ended session must not re-enter active")
	}
}

func TestBrokerTimeoutsAndTicketReplay(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	nowFn := func() time.Time { return now }
	dir := t.TempDir()

	reg, _ := registry.New(registry.NewMemoryStore(), nowFn, 30*time.Second)
	_, _ = reg.Register(model.DeviceRecord{
		DeviceID: "dev-1",
		Name:     "WinHost",
		Platform: "windows",
		RustDesk: model.RustDeskStatus{Installed: model.TriYes, PeerID: "12345", Online: true},
		Network:  model.NetworkInfo{LAN: true, Addresses: []model.Address{{IP: "192.168.1.10", Kind: "lan4"}}},
	})

	tm := auth.NewTokenManager([]byte("01234567890123456789012345678901"), nowFn)
	al := audit.NewLogger(filepath.Join(dir, "audit.jsonl"), nowFn)
	brk, err := New(Options{
		StorePath: filepath.Join(dir, "sessions.json"),
		Registry:  reg,
		Tokens:    tm,
		Audit:     al,
		Now:       nowFn,
	})
	if err != nil {
		t.Fatalf("new broker: %v", err)
	}

	// 1. preparing > 30s -> agent_unreachable
	s1, err := brk.CreateSession("alice", hubclient.CreateSessionRequest{DeviceID: "dev-1", Mode: model.ModeSupport})
	if err != nil {
		t.Fatalf("create s1: %v", err)
	}
	_, _ = brk.PrepareSession(s1.SessionID)
	now = now.Add(31 * time.Second)
	brk.Sweep()
	got1, _ := brk.GetSession(s1.SessionID)
	if got1.State != model.SessionStateFailed || got1.ErrorCode != model.ErrAgentUnreachable {
		t.Fatalf("expected agent_unreachable, got %+v", got1)
	}

	// 2. ticket replay -> ticket_used, and keepalive_lost after 30s active
	_, _ = reg.Heartbeat("dev-1", registry.HeartbeatInput{
		Online:   true,
		RustDesk: model.RustDeskStatus{Installed: model.TriYes, PeerID: "12345", Online: true},
	})
	s2, err := brk.CreateSession("alice", hubclient.CreateSessionRequest{DeviceID: "dev-1", Mode: model.ModeSupport})
	if err != nil {
		t.Fatalf("create s2: %v", err)
	}
	_, _ = brk.PrepareSession(s2.SessionID)
	cmds := brk.Commands().WaitForCommands(context.Background(), "dev-1", 0)
	if len(cmds) != 1 || cmds[0].Type != "prepare_session" {
		t.Fatalf("expected prepare_session command, got %+v", cmds)
	}
	_, err = brk.ApproveSession("dev-1", s2.SessionID, hubclient.ApproveSessionRequest{Approved: true, LeaseID: "l-1"})
	if err != nil {
		t.Fatalf("approve s2: %v", err)
	}
	ticket, err := brk.StartSession(s2.SessionID)
	if err != nil {
		t.Fatalf("start s2: %v", err)
	}
	if _, err := brk.StartSession(s2.SessionID); err == nil {
		t.Fatalf("expected ticket_used on second start")
	} else {
		var be *BrokerError
		if !errors.As(err, &be) || be.Code != model.ErrTicketUsed {
			t.Fatalf("expected ticket_used error, got %v", err)
		}
	}
	if _, err := brk.RedeemTicket(ticket.Ticket); err != nil {
		t.Fatalf("first redeem: %v", err)
	}
	if _, err := brk.RedeemTicket(ticket.Ticket); err == nil {
		t.Fatalf("expected ticket_used on ticket string replay")
	}

	// Keepalive lost after 31s
	now = now.Add(31 * time.Second)
	brk.Sweep()
	got2, _ := brk.GetSession(s2.SessionID)
	if got2.State != model.SessionStateFailed || got2.ErrorCode != model.ErrKeepaliveLost {
		t.Fatalf("expected keepalive_lost, got %+v", got2)
	}
}
