package common

import (
	"context"
	"encoding/hex"
	"errors"
	"log"
	"strings"
	"time"

	"remotehub/control-plane/auth"
	"remotehub/host-agent/capability-probe"
	"remotehub/host-agent/moonlight-adapter"
	"remotehub/host-agent/process-supervisor"
	"remotehub/host-agent/rustdesk-adapter"
	"remotehub/pkg/hubclient"
	"remotehub/pkg/model"
)

type Agent struct {
	Cfg       Config
	Hub       *hubclient.Client
	Leases    *LeaseManager
	Confirmer Confirmer
	RustDesk  *rustdesk.HostAdapter
	Sunshine  *moonlight.SunshineClient
	CapTokens *auth.TokenManager
	Now       func() time.Time
	ProbeFn   func(context.Context) model.DeviceRecord

	RustDeskSup *supervisor.Supervisor
	SunshineSup *supervisor.Supervisor
}

func NewAgent(cfg Config, hub *hubclient.Client, leases *LeaseManager, confirmer Confirmer) *Agent {
	sunshinePass, _ := ReadPasswordFile(cfg.SunshineAPI.PasswordFile)
	sc := &moonlight.SunshineClient{
		BinaryOverride: cfg.SunshinePath,
		NVHTTPBaseURL:  cfg.SunshineAPI.NVHTTPURL,
		WebBaseURL:     cfg.SunshineAPI.BaseURL,
		User:           cfg.SunshineAPI.User,
		Password:       sunshinePass,
	}
	rd := &rustdesk.HostAdapter{
		BinaryOverride: cfg.RustDeskPath,
	}

	var capTM *auth.TokenManager
	if cfg.CapabilitySecret != "" {
		if sec, err := hex.DecodeString(strings.TrimSpace(cfg.CapabilitySecret)); err == nil && len(sec) >= 16 {
			capTM = auth.NewTokenManager(sec, nil)
		}
	}

	a := &Agent{
		Cfg:       cfg,
		Hub:       hub,
		Leases:    leases,
		Confirmer: confirmer,
		RustDesk:  rd,
		Sunshine:  sc,
		CapTokens: capTM,
		Now:       time.Now,
	}
	if leases != nil {
		leases.ExternalBusy = func(displayID string) (bool, string) {
			info, err := a.Sunshine.GetServerInfo(context.Background())
			if err == nil && info.IsBusy() {
				return true, "sunshine_streaming"
			}
			return false, ""
		}
	}
	return a
}

func (a *Agent) ProbeDevice(ctx context.Context) model.DeviceRecord {
	var rec model.DeviceRecord
	if a.ProbeFn != nil {
		rec = a.ProbeFn(ctx)
	} else {
		rec = probe.Probe(ctx, probe.Options{
			DeviceID:     a.Cfg.DeviceID,
			Name:         a.Cfg.DeviceName,
			AgentVersion: "0.1.0",
			ExtraWGCIDRs: a.Cfg.WGCIDRs,
			Now:          a.Now,
		})
	}
	rec.RustDesk = a.RustDesk.Status(ctx)
	rec.Sunshine = a.Sunshine.Status(ctx)
	if a.Leases != nil {
		rec.Leases = a.Leases.ActiveLeases()
	}
	return rec
}

func (a *Agent) Register(ctx context.Context) (model.DeviceRecord, error) {
	rec := a.ProbeDevice(ctx)
	return a.Hub.RegisterDevice(ctx, rec)
}

func (a *Agent) HeartbeatOnce(ctx context.Context) (model.DeviceRecord, error) {
	rec := a.ProbeDevice(ctx)
	leases := rec.Leases
	if leases == nil {
		leases = []model.Lease{}
	}
	return a.Hub.Heartbeat(ctx, a.Cfg.DeviceID, hubclient.HeartbeatRequest{
		Online:              true,
		RustDesk:            rec.RustDesk,
		Sunshine:            rec.Sunshine,
		Capabilities:        &rec.Capabilities,
		Network:             &rec.Network,
		Leases:              leases,
		LastPermissionError: rec.LastPermissionError,
	})
}

func (a *Agent) validateCommand(cmd model.AgentCommand) error {
	now := a.Now()
	if !cmd.ExpiresAt.IsZero() && now.After(cmd.ExpiresAt) {
		return errors.New("command_expired")
	}
	if cmd.DeviceID != "" && cmd.DeviceID != a.Cfg.DeviceID {
		return errors.New(model.ErrForbidden)
	}
	if a.CapTokens != nil {
		if cmd.CapabilityToken == "" {
			return errors.New(model.ErrUnauthorized)
		}
		claims, err := a.CapTokens.Verify(cmd.CapabilityToken)
		if err != nil {
			return err
		}
		if claims.DeviceID != a.Cfg.DeviceID || claims.SessionID != cmd.SessionID || claims.Scope != cmd.Type {
			return errors.New(model.ErrForbidden)
		}
	}
	return nil
}

func (a *Agent) HandleCommand(ctx context.Context, cmd model.AgentCommand) {
	if err := a.validateCommand(cmd); err != nil {
		_ = a.Hub.PostCommandResult(ctx, cmd.CommandID, model.CommandResult{
			CommandID: cmd.CommandID,
			Success:   false,
			ErrorCode: model.ErrUnauthorized,
			Detail:    err.Error(),
		})
		return
	}

	switch cmd.Type {
	case "prepare_session":
		a.handlePrepareSession(ctx, cmd)
	case "release_session":
		if a.Leases != nil {
			a.Leases.ReleaseBySession(cmd.SessionID)
		}
		_ = a.Hub.PostCommandResult(ctx, cmd.CommandID, model.CommandResult{
			CommandID: cmd.CommandID,
			Success:   true,
		})
	case "submit_pin":
		a.handleSubmitPIN(ctx, cmd)
	}
}

func (a *Agent) handlePrepareSession(ctx context.Context, cmd model.AgentCommand) {
	displayID := cmd.DisplayID
	if displayID == "" {
		displayID = "display-1"
	}
	lease, err := a.Leases.Acquire(displayID, cmd.SessionID, cmd.Mode, 2*time.Minute)
	if err != nil {
		errCode := model.ErrDisplayBusy
		if !strings.Contains(err.Error(), model.ErrDisplayBusy) {
			errCode = "lease_acquire_failed"
		}
		_, _ = a.Hub.ApproveSession(ctx, cmd.SessionID, hubclient.ApproveSessionRequest{
			Approved:    false,
			ErrorCode:   errCode,
			ErrorDetail: err.Error(),
		})
		_ = a.Hub.PostCommandResult(ctx, cmd.CommandID, model.CommandResult{
			CommandID: cmd.CommandID,
			Success:   false,
			ErrorCode: errCode,
			Detail:    err.Error(),
		})
		return
	}

	perms := model.Permissions{View: true, Input: true}
	if cmd.Permissions != nil {
		perms = *cmd.Permissions
	}
	approved := false
	if a.Confirmer != nil {
		ok, cerr := a.Confirmer.Confirm(ctx, SessionPrompt{
			SessionID:      cmd.SessionID,
			ControllerName: cmd.ControllerName,
			Mode:           cmd.Mode,
			Permissions:    perms,
		})
		if cerr == nil && ok {
			approved = true
		}
	}

	if !approved {
		_, _ = a.Leases.Release(lease.LeaseID)
		_, _ = a.Hub.ApproveSession(ctx, cmd.SessionID, hubclient.ApproveSessionRequest{
			Approved:  false,
			ErrorCode: model.ErrTargetDenied,
		})
		_ = a.Hub.PostCommandResult(ctx, cmd.CommandID, model.CommandResult{
			CommandID: cmd.CommandID,
			Success:   true,
		})
		return
	}

	confirmed, err := a.Leases.Confirm(lease.LeaseID, 10*time.Minute)
	if err != nil {
		_, _ = a.Leases.Release(lease.LeaseID)
		_, _ = a.Hub.ApproveSession(ctx, cmd.SessionID, hubclient.ApproveSessionRequest{
			Approved:    false,
			ErrorCode:   "lease_confirm_failed",
			ErrorDetail: err.Error(),
		})
		return
	}

	_, _ = a.Hub.ApproveSession(ctx, cmd.SessionID, hubclient.ApproveSessionRequest{
		Approved: true,
		LeaseID:  confirmed.LeaseID,
	})
	_ = a.Hub.PostCommandResult(ctx, cmd.CommandID, model.CommandResult{
		CommandID: cmd.CommandID,
		Success:   true,
	})
}

func (a *Agent) handleSubmitPIN(ctx context.Context, cmd model.AgentCommand) {
	err := a.Sunshine.SubmitPIN(ctx, cmd.PIN, cmd.ClientName, cmd.ExpectedClientI)
	if err != nil {
		_ = a.Hub.PostCommandResult(ctx, cmd.CommandID, model.CommandResult{
			CommandID: cmd.CommandID,
			Success:   false,
			ErrorCode: model.ErrPairingFailed,
			Detail:    err.Error(),
		})
		return
	}
	_ = a.Hub.PostCommandResult(ctx, cmd.CommandID, model.CommandResult{
		CommandID: cmd.CommandID,
		Success:   true,
	})
}

func (a *Agent) LocalRevokeSession(ctx context.Context, sessionID string) error {
	if a.Leases != nil {
		a.Leases.ReleaseBySession(sessionID)
	}
	_, err := a.Hub.StopSession(ctx, sessionID, hubclient.StopSessionRequest{
		Reason:    "local_target_revoke",
		ErrorCode: model.ErrTargetRevoked,
	})
	return err
}

func (a *Agent) Run(ctx context.Context) error {
	if _, err := a.Register(ctx); err != nil {
		return err
	}

	hbTicker := time.NewTicker(10 * time.Second)
	defer hbTicker.Stop()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-hbTicker.C:
				if _, err := a.HeartbeatOnce(ctx); err != nil {
					log.Printf("heartbeat failed: %v", err)
				}
			}
		}
	}()

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		cmds, err := a.Hub.PollCommands(ctx, "25s")
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
			}
			continue
		}
		for _, cmd := range cmds {
			cmdCopy := cmd
			go a.HandleCommand(ctx, cmdCopy)
		}
	}
}
