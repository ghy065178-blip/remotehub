package shell

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"remotehub/pkg/hubclient"
	"remotehub/pkg/model"
)

type persistedSession struct {
	SessionID   string `json:"session_id"`
	PID         int    `json:"pid"`
	Mode        string `json:"mode"`
	Adapter     string `json:"adapter"`
	NetworkPath string `json:"network_path"`
}

type ConnectRequest struct {
	DeviceID            string
	Mode                string
	RequestedDisplayID  string
	RequestedResolution string
	RequestedFPS        int
	RequestedBitrateBPS int64
	RequestedCodec      string
	RequestedYUV444     bool
	RequestedHDR        bool
	PerformanceOverlay  bool
	Permissions         model.Permissions
	ControllerAddresses []model.Address
}

type Runner struct {
	Cfg               ControllerConfig
	Hub               *hubclient.Client
	Launcher          *Launcher
	KeepaliveInterval time.Duration
	PollInterval      time.Duration

	mu     sync.Mutex
	active map[string]int
}

func NewRunner(cfg ControllerConfig, hub *hubclient.Client, launcher *Launcher) *Runner {
	return &Runner{
		Cfg:               cfg,
		Hub:               hub,
		Launcher:          launcher,
		KeepaliveInterval: 5 * time.Second,
		PollInterval:      100 * time.Millisecond,
		active:            make(map[string]int),
	}
}

func (r *Runner) stateFile(sessionID string) string {
	if r.Cfg.StateDir == "" {
		return ""
	}
	return filepath.Join(r.Cfg.StateDir, sessionID+".json")
}

func (r *Runner) saveSessionState(ps persistedSession) {
	p := r.stateFile(ps.SessionID)
	if p == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	b, _ := json.Marshal(ps)
	_ = os.WriteFile(p, b, 0o600)
}

func (r *Runner) removeSessionState(sessionID string) {
	p := r.stateFile(sessionID)
	if p != "" {
		_ = os.Remove(p)
	}
}

// ReattachExisting picks up any still-running client process from before a shell restart
// without terminating active RustDesk or Moonlight sessions.
func (r *Runner) ReattachExisting(ctx context.Context) int {
	if r.Cfg.StateDir == "" {
		return 0
	}
	entries, err := os.ReadDir(r.Cfg.StateDir)
	if err != nil {
		return 0
	}
	count := 0
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(r.Cfg.StateDir, entry.Name()))
		if err != nil {
			continue
		}
		var ps persistedSession
		if err := json.Unmarshal(raw, &ps); err != nil || ps.SessionID == "" || ps.PID <= 0 {
			continue
		}
		if !isProcessAlive(ps.PID) {
			r.removeSessionState(ps.SessionID)
			continue
		}
		count++
		r.mu.Lock()
		r.active[ps.SessionID] = ps.PID
		r.mu.Unlock()
		go r.watchDetachedPID(ctx, ps)
	}
	return count
}

func (r *Runner) watchDetachedPID(ctx context.Context, ps persistedSession) {
	keep := r.KeepaliveInterval
	if keep <= 0 {
		keep = 5 * time.Second
	}
	ticker := time.NewTicker(keep)
	defer ticker.Stop()

	for {
		if !isProcessAlive(ps.PID) {
			code := 0
			_, _ = r.Hub.StopSession(context.Background(), ps.SessionID, hubclient.StopSessionRequest{
				Reason:   "detached_client_exited",
				ExitCode: &code,
			})
			r.removeSessionState(ps.SessionID)
			r.mu.Lock()
			delete(r.active, ps.SessionID)
			r.mu.Unlock()
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _ = r.Hub.PostStats(ctx, ps.SessionID, model.SessionStats{
				ClientState: "running",
				PID:         ps.PID,
				NetworkPath: ps.NetworkPath,
			})
		}
	}
}

func (r *Runner) StartAsync(ctx context.Context, req ConnectRequest) (model.SessionRecord, error) {
	sess, err := r.prepareAndApprove(ctx, req)
	if err != nil {
		return model.SessionRecord{}, err
	}
	go func() {
		_, _ = r.runApprovedSession(context.Background(), sess)
	}()
	return sess, nil
}

func (r *Runner) ConnectAndWait(ctx context.Context, req ConnectRequest) (model.SessionRecord, error) {
	sess, err := r.prepareAndApprove(ctx, req)
	if err != nil {
		return model.SessionRecord{}, err
	}
	return r.runApprovedSession(ctx, sess)
}

func (r *Runner) prepareAndApprove(ctx context.Context, req ConnectRequest) (model.SessionRecord, error) {
	addrs := req.ControllerAddresses
	if len(addrs) == 0 {
		addrs = r.Cfg.ControllerAddresses
	}
	sess, err := r.Hub.CreateSession(ctx, hubclient.CreateSessionRequest{
		DeviceID:            req.DeviceID,
		ControllerDeviceID:  r.Cfg.ControllerDeviceID,
		ControllerName:      r.Cfg.ControllerName,
		ControllerAddresses: addrs,
		Mode:                req.Mode,
		RequestedDisplayID:  req.RequestedDisplayID,
		RequestedResolution: req.RequestedResolution,
		RequestedFPS:        req.RequestedFPS,
		RequestedBitrateBPS: req.RequestedBitrateBPS,
		RequestedCodec:      req.RequestedCodec,
		RequestedYUV444:     req.RequestedYUV444,
		RequestedHDR:        req.RequestedHDR,
		PerformanceOverlay:  req.PerformanceOverlay,
		Permissions:         req.Permissions,
	})
	if err != nil {
		return model.SessionRecord{}, err
	}
	sess, err = r.Hub.PrepareSession(ctx, sess.SessionID)
	if err != nil {
		return model.SessionRecord{}, err
	}

	poll := r.PollInterval
	if poll <= 0 {
		poll = 100 * time.Millisecond
	}
	for {
		cur, err := r.Hub.GetSession(ctx, sess.SessionID)
		if err != nil {
			return model.SessionRecord{}, err
		}
		switch cur.State {
		case model.SessionStateApproved:
			return cur, nil
		case model.SessionStateFailed, model.SessionStateEnded:
			return cur, errors.New(cur.ErrorCode)
		}
		select {
		case <-ctx.Done():
			return cur, ctx.Err()
		case <-time.After(poll):
		}
	}
}

func (r *Runner) runApprovedSession(ctx context.Context, sess model.SessionRecord) (model.SessionRecord, error) {
	ticket, err := r.Hub.StartSession(ctx, sess.SessionID)
	if err != nil {
		return sess, err
	}

	if ticket.Mode == model.ModeHighFPS && ticket.PairRequired {
		if err := r.Launcher.PairMoonlight(ctx, ticket); err != nil {
			_, _ = r.Hub.StopSession(ctx, sess.SessionID, hubclient.StopSessionRequest{
				ErrorCode:   model.ErrPairingFailed,
				ErrorDetail: err.Error(),
			})
			return r.Hub.GetSession(ctx, sess.SessionID)
		}
	}

	cmd, err := r.Launcher.StartClient(ticket)
	if err != nil {
		_, _ = r.Hub.StopSession(ctx, sess.SessionID, hubclient.StopSessionRequest{
			ErrorCode:   "client_launch_failed",
			ErrorDetail: err.Error(),
		})
		return r.Hub.GetSession(ctx, sess.SessionID)
	}

	pid := cmd.Process.Pid
	r.mu.Lock()
	r.active[sess.SessionID] = pid
	r.mu.Unlock()
	r.saveSessionState(persistedSession{
		SessionID:   sess.SessionID,
		PID:         pid,
		Mode:        ticket.Mode,
		Adapter:     ticket.Adapter,
		NetworkPath: ticket.NetworkPath,
	})

	_, _ = r.Hub.PostStats(ctx, sess.SessionID, model.SessionStats{
		ClientState: "running",
		PID:         pid,
		NetworkPath: ticket.NetworkPath,
	})

	waitCh := make(chan error, 1)
	go func() {
		waitCh <- cmd.Wait()
	}()

	keep := r.KeepaliveInterval
	if keep <= 0 {
		keep = 5 * time.Second
	}
	ticker := time.NewTicker(keep)
	defer ticker.Stop()

	for {
		select {
		case waitErr := <-waitCh:
			exitCode := 0
			if cmd.ProcessState != nil {
				exitCode = cmd.ProcessState.ExitCode()
			} else if waitErr != nil {
				exitCode = 1
			}
			stopReq := hubclient.StopSessionRequest{
				Reason:   "client_exited",
				ExitCode: &exitCode,
			}
			if exitCode != 0 {
				stopReq.ErrorCode = "client_exit_nonzero"
				if waitErr != nil {
					stopReq.ErrorDetail = waitErr.Error()
				}
			}
			_, _ = r.Hub.StopSession(context.Background(), sess.SessionID, stopReq)
			r.removeSessionState(sess.SessionID)
			r.mu.Lock()
			delete(r.active, sess.SessionID)
			r.mu.Unlock()
			return r.Hub.GetSession(context.Background(), sess.SessionID)

		case <-ctx.Done():
			// Controller shell exiting intentionally does NOT kill the running RustDesk/Moonlight process.
			return r.Hub.GetSession(context.Background(), sess.SessionID)

		case <-ticker.C:
			_, _ = r.Hub.PostStats(ctx, sess.SessionID, model.SessionStats{
				ClientState: "running",
				PID:         pid,
				NetworkPath: ticket.NetworkPath,
			})
		}
	}
}
