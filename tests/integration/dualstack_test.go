package integration

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"remotehub/control-plane/api"
	"remotehub/control-plane/audit"
	"remotehub/control-plane/auth"
	"remotehub/control-plane/device-registry"
	"remotehub/control-plane/session-broker"
	"remotehub/desktop-shell"
	"remotehub/host-agent/common"
	"remotehub/host-agent/moonlight-adapter"
	"remotehub/host-agent/rustdesk-adapter"
	"remotehub/pkg/hubclient"
	"remotehub/pkg/memtransport"
	"remotehub/pkg/model"
	"remotehub/tests/adapters/fakes"
)

func TestMain(m *testing.M) {
	fakes.MaybeRunFakeBinary()
	os.Exit(m.Run())
}

type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *testClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type harness struct {
	t         *testing.T
	dir       string
	clock     *testClock
	registry  *registry.Registry
	broker    *broker.Broker
	auditPath string
	sessPath  string
	server    *api.Server
	httpCli   *http.Client
	opClient  *hubclient.Client
	opToken   string
	tokens    *auth.TokenManager
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	dir := t.TempDir()
	clk := &testClock{now: time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)}
	sec, err := auth.LoadOrCreateSecret(filepath.Join(dir, "hub.secret"))
	if err != nil {
		t.Fatalf("secret: %v", err)
	}
	tm := auth.NewTokenManager(sec, clk.Now)
	us, err := auth.NewUserStore(filepath.Join(dir, "users.json"))
	if err != nil {
		t.Fatalf("users: %v", err)
	}
	opToken, err := us.AddUser("operator1", auth.RoleOperator)
	if err != nil {
		t.Fatalf("add operator: %v", err)
	}
	es, err := auth.NewEnrollmentStore(filepath.Join(dir, "enroll.json"), clk.Now)
	if err != nil {
		t.Fatalf("enroll store: %v", err)
	}
	reg, err := registry.New(registry.NewFileStore(filepath.Join(dir, "devices.json")), clk.Now, 30*time.Second)
	if err != nil {
		t.Fatalf("registry: %v", err)
	}
	auditPath := filepath.Join(dir, "audit.jsonl")
	aud := audit.NewLogger(auditPath, clk.Now)
	sessPath := filepath.Join(dir, "sessions.json")
	brk, err := broker.New(broker.Options{
		StorePath:      sessPath,
		Registry:       reg,
		Tokens:         tm,
		Audit:          aud,
		Now:            clk.Now,
		ForbiddenHosts: []string{"198.51.100.250:21117"},
	})
	if err != nil {
		t.Fatalf("broker: %v", err)
	}
	srv := api.NewServer(api.Config{
		Registry:   reg,
		Broker:     brk,
		Tokens:     tm,
		Users:      us,
		Enrollment: es,
		Audit:      aud,
	})
	httpCli := memtransport.NewClient(srv)
	return &harness{
		t:         t,
		dir:       dir,
		clock:     clk,
		registry:  reg,
		broker:    brk,
		auditPath: auditPath,
		sessPath:  sessPath,
		server:    srv,
		httpCli:   httpCli,
		opClient:  hubclient.New("http://hub.local", opToken, httpCli),
		opToken:   opToken,
		tokens:    tm,
	}
}

func (h *harness) enrollAgent(deviceID string, fakeSunshineHTTP *http.Client, autoApprove bool, rdExitAfterMs, rdExitCode string) (*common.Agent, *common.LeaseManager, *hubclient.Client) {
	h.t.Helper()
	ec, err := h.opClient.CreateEnrollmentCode(context.Background())
	if err != nil {
		h.t.Fatalf("create enroll code: %v", err)
	}
	anon := hubclient.New("http://hub.local", "", h.httpCli)
	er, err := anon.Enroll(context.Background(), hubclient.EnrollRequest{
		Code:     ec.Code,
		DeviceID: deviceID,
		Name:     "WinRig-" + deviceID,
		Platform: "windows",
	})
	if err != nil {
		h.t.Fatalf("enroll: %v", err)
	}

	exe, err := os.Executable()
	if err != nil {
		h.t.Fatalf("executable: %v", err)
	}
	lm, err := common.NewLeaseManager(filepath.Join(h.dir, deviceID+"-leases.json"), h.clock.Now)
	if err != nil {
		h.t.Fatalf("lease manager: %v", err)
	}

	var confirmer common.Confirmer
	if autoApprove {
		h.t.Setenv("REMOTEHUB_DEV", "1")
		c, err := common.NewAutoApproveConfirmer()
		if err != nil {
			h.t.Fatalf("auto approve: %v", err)
		}
		confirmer = c
	} else {
		confirmer = denyConfirmer{}
	}

	agentClient := hubclient.New("http://hub.local", er.DeviceToken, h.httpCli)
	cfg := common.Config{
		HubURL:       "http://hub.local",
		DeviceID:     deviceID,
		DeviceName:   "WinRig-" + deviceID,
		DeviceToken:  er.DeviceToken,
		RustDeskPath: exe,
		SunshinePath: exe,
	}
	ag := common.NewAgent(cfg, agentClient, lm, confirmer)
	ag.Now = h.clock.Now
	ag.RustDesk = &rustdesk.HostAdapter{
		BinaryOverride: exe,
		ExtraEnv:       []string{"REMOTEHUB_FAKE_MODE=rustdesk", "FAKE_PEER_ID=888777666"},
		IsProcessAlive: func() bool { return true },
	}
	ag.Sunshine = &moonlight.SunshineClient{
		BinaryOverride: exe,
		NVHTTPBaseURL:  "http://sunshine.local",
		WebBaseURL:     "https://sunshine.local",
		User:           "admin",
		Password:       "sunpass",
		HTTPClient:     fakeSunshineHTTP,
		PollInterval:   5 * time.Millisecond,
		MaxPairWait:    2 * time.Second,
	}
	_ = rdExitAfterMs
	_ = rdExitCode
	return ag, lm, agentClient
}

type denyConfirmer struct{}

func (denyConfirmer) Confirm(ctx context.Context, p common.SessionPrompt) (bool, error) {
	return false, nil
}

type fakeSunshine struct {
	mu          sync.Mutex
	running     bool
	streaming   bool
	paired      []string
	submitted   []string
	pendingID   string
	pendingAddr string
}

func (f *fakeSunshine) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /serverinfo", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if !f.running {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		state := "SUNSHINE_SERVER_FREE"
		game := "0"
		if f.streaming {
			state = "SUNSHINE_SERVER_BUSY"
			game = "1"
		}
		_, _ = w.Write([]byte(`<root status_code="200"><hostname>WinRig</hostname><appversion>2026.9</appversion><uniqueid>SUN-HOST-01</uniqueid><currentgame>` + game + `</currentgame><state>` + state + `</state></root>`))
	})
	mux.HandleFunc("GET /api/clients/list", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if !f.running {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		var certs []map[string]any
		for _, n := range f.paired {
			certs = append(certs, map[string]any{"name": n, "uuid": "u-" + n, "enabled": true})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"named_certs": certs, "status": true})
	})
	mux.HandleFunc("GET /api/pin", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.pendingID == "" {
			_, _ = w.Write([]byte(`{"pairings":[]}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"pairings": []map[string]string{
				{"id": f.pendingID, "name": "roth", "address": f.pendingAddr},
			},
		})
	})
	mux.HandleFunc("POST /api/pin", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		var body struct {
			PairingID string `json:"pairing_id"`
			PIN       string `json:"pin"`
			Name      string `json:"name"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.PairingID != f.pendingID || body.PIN == "" || body.Name == "" {
			_, _ = w.Write([]byte(`{"status":false}`))
			return
		}
		f.submitted = append(f.submitted, body.PIN)
		f.paired = append(f.paired, body.Name)
		f.pendingID = ""
		_, _ = w.Write([]byte(`{"status":true}`))
	})
	return mux
}

func registerBaseDevice(t *testing.T, ag *common.Agent, agentCli *hubclient.Client) {
	t.Helper()
	ag.ProbeFn = func(ctx context.Context) model.DeviceRecord {
		return model.DeviceRecord{
			DeviceID:     ag.Cfg.DeviceID,
			Name:         ag.Cfg.DeviceName,
			Platform:     "windows",
			OSVersion:    "11",
			AgentVersion: "0.1.0",
			Capabilities: model.Capabilities{
				HostModes:       []string{model.ModeSupport, model.ModeHighFPS},
				ControllerModes: []string{model.ModeSupport, model.ModeHighFPS},
				Codecs:          []string{"h264", "hevc"},
				HardwareEncoder: model.TriYes,
				EncoderName:     "nvenc",
				MaxWidth:        1920,
				MaxHeight:       1080,
				MaxFPS:          144,
				ProbedAt:        ag.Now(),
			},
			Network: model.NetworkInfo{
				LAN:       true,
				IPv4:      true,
				Addresses: []model.Address{{IP: "192.168.10.20", Kind: "lan4"}},
			},
		}
	}
	if _, err := ag.Register(context.Background()); err != nil {
		t.Fatalf("register device: %v", err)
	}
}

func startAgentPoller(ctx context.Context, ag *common.Agent, agentCli *hubclient.Client) {
	go func() {
		for ctx.Err() == nil {
			cmds, err := agentCli.PollCommands(ctx, "200ms")
			if err != nil {
				time.Sleep(10 * time.Millisecond)
				continue
			}
			for _, cmd := range cmds {
				c := cmd
				go ag.HandleCommand(ctx, c)
			}
		}
	}()
}

func TestDualStackIntegration_AllScenarios(t *testing.T) {
	h := newHarness(t)
	fs := &fakeSunshine{running: true, pendingID: "0123456789abcdef0123456789abcdef", pendingAddr: "::ffff:192.168.10.5"}
	sunClient := memtransport.NewClient(fs.handler())

	ag, lm, agentCli := h.enrollAgent("dev-win-1", sunClient, true, "", "")
	registerBaseDevice(t, ag, agentCli)

	// Scenario 1: Device registered and both protocol statuses accurate in list.
	devs, err := h.opClient.ListDevices(context.Background())
	if err != nil || len(devs) != 1 {
		t.Fatalf("list devices: %+v err=%v", devs, err)
	}
	d := devs[0]
	if d.RustDesk.Installed != model.TriYes || d.RustDesk.PeerID != "888777666" || !d.Sunshine.Running || d.Sunshine.HostID != "SUN-HOST-01" {
		t.Fatalf("unexpected device protocol statuses: rustdesk=%+v sunshine=%+v", d.RustDesk, d.Sunshine)
	}
	if !d.Modes[model.ModeSupport].Available || !d.Modes[model.ModeHighFPS].Available {
		t.Fatalf("expected both modes available, got %+v", d.Modes)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startAgentPoller(ctx, ag, agentCli)

	exe, _ := os.Executable()
	ctrlCfg := shell.ControllerConfig{
		HubURL:              "http://hub.local",
		Token:               h.opToken,
		ControllerDeviceID:  "ctrl-mac-1",
		ControllerName:      "mac1",
		RustDeskPath:        exe,
		MoonlightPath:       exe,
		ForbiddenHosts:      []string{"198.51.100.250:21117"},
		ControllerAddresses: []model.Address{{IP: "192.168.10.5", Kind: "lan4"}},
		StateDir:            filepath.Join(h.dir, "ctrl-sessions"),
	}

	// Scenario 2: support mode runs end-to-end and releases lease on exit.
	launcherSupport := &shell.Launcher{
		RustDeskPath: exe,
		RustDeskEnv:  []string{"REMOTEHUB_FAKE_MODE=rustdesk", "FAKE_EXIT_AFTER_MS=80", "FAKE_EXIT_CODE=0"},
	}
	runnerSupport := shell.NewRunner(ctrlCfg, h.opClient, launcherSupport)
	runnerSupport.KeepaliveInterval = 20 * time.Millisecond
	runnerSupport.PollInterval = 15 * time.Millisecond

	sSupport, err := runnerSupport.ConnectAndWait(ctx, shell.ConnectRequest{
		DeviceID:    "dev-win-1",
		Mode:        model.ModeSupport,
		Permissions: model.Permissions{View: true, Input: true},
	})
	if err != nil {
		t.Fatalf("support ConnectAndWait: %v", err)
	}
	// Wait briefly for release_session ack
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		sSupport, _ = h.opClient.GetSession(ctx, sSupport.SessionID)
		if sSupport.State == model.SessionStateEnded && len(lm.ActiveLeases()) == 0 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if sSupport.State != model.SessionStateEnded || len(lm.ActiveLeases()) != 0 {
		t.Fatalf("expected support ended & lease released, got state=%s leases=%d", sSupport.State, len(lm.ActiveLeases()))
	}

	// Scenario 3: high_fps first-time pairing (pairing_id flow, PIN never leaked to audit/sessions.json) -> active -> ended.
	launcherHF := &shell.Launcher{
		MoonlightPath:  exe,
		MoonlightEnv:   []string{"REMOTEHUB_FAKE_MODE=moonlight", "FAKE_EXIT_AFTER_MS=100", "FAKE_EXIT_CODE=0"},
		ForbiddenHosts: ctrlCfg.ForbiddenHosts,
	}
	runnerHF := shell.NewRunner(ctrlCfg, h.opClient, launcherHF)
	runnerHF.KeepaliveInterval = 25 * time.Millisecond
	runnerHF.PollInterval = 15 * time.Millisecond

	sHF, err := runnerHF.ConnectAndWait(ctx, shell.ConnectRequest{
		DeviceID:            "dev-win-1",
		Mode:                model.ModeHighFPS,
		RequestedResolution: "1920x1080",
		RequestedFPS:        120,
		RequestedBitrateBPS: 30000000,
		Permissions:         model.Permissions{View: true, Input: true},
	})
	if err != nil {
		t.Fatalf("high_fps ConnectAndWait: %v", err)
	}
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		sHF, _ = h.opClient.GetSession(ctx, sHF.SessionID)
		if sHF.State == model.SessionStateEnded {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if sHF.State != model.SessionStateEnded || sHF.NetworkPath != model.PathLAN {
		t.Fatalf("expected high_fps ended via lan, got state=%s path=%s", sHF.State, sHF.NetworkPath)
	}
	if len(fs.submitted) != 1 {
		t.Fatalf("expected 1 submitted PIN to Sunshine, got %v", fs.submitted)
	}
	submittedPIN := fs.submitted[0]
	auditRaw, _ := os.ReadFile(h.auditPath)
	sessRaw, _ := os.ReadFile(h.sessPath)
	if strings.Contains(string(auditRaw), submittedPIN) || strings.Contains(string(sessRaw), submittedPIN) {
		t.Fatalf("pairing PIN %q leaked into audit or sessions storage!", submittedPIN)
	}

	// Scenario 4: active high_fps session blocks new support session with display_busy.
	launcherLongHF := &shell.Launcher{
		MoonlightPath:  exe,
		MoonlightEnv:   []string{"REMOTEHUB_FAKE_MODE=moonlight"}, // blocks until SIGTERM
		ForbiddenHosts: ctrlCfg.ForbiddenHosts,
	}
	runnerLong := shell.NewRunner(ctrlCfg, h.opClient, launcherLongHF)
	runnerLong.KeepaliveInterval = 30 * time.Millisecond
	runnerLong.PollInterval = 15 * time.Millisecond

	// Refresh heartbeat so paired client is recorded and device stays online
	_, _ = ag.HeartbeatOnce(ctx)
	sBusy, err := runnerLong.StartAsync(ctx, shell.ConnectRequest{
		DeviceID:            "dev-win-1",
		Mode:                model.ModeHighFPS,
		RequestedFPS:        120,
		RequestedBitrateBPS: 30000000,
		Permissions:         model.Permissions{View: true, Input: true},
	})
	if err != nil {
		t.Fatalf("start long high_fps: %v", err)
	}
	// Wait until active
	for time.Now().Before(time.Now().Add(2 * time.Second)) {
		cur, _ := h.opClient.GetSession(ctx, sBusy.SessionID)
		if cur.State == model.SessionStateActive {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if _, err := h.opClient.CreateSession(ctx, hubclient.CreateSessionRequest{
		DeviceID: "dev-win-1",
		Mode:     model.ModeSupport,
	}); err == nil {
		t.Fatalf("expected display_busy when high_fps active")
	} else {
		var apiErr *hubclient.APIStatusError
		if !errors.As(err, &apiErr) || apiErr.Body.Error != model.ErrDisplayBusy {
			t.Fatalf("expected display_busy, got %v", err)
		}
	}
	_, _ = h.opClient.StopSession(ctx, sBusy.SessionID, hubclient.StopSessionRequest{Reason: "cleanup"})
	for time.Now().Before(time.Now().Add(2 * time.Second)) {
		if len(lm.ActiveLeases()) == 0 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}

	// Scenario 7: client exits non-zero -> failed (not stuck in active).
	launcherFailExit := &shell.Launcher{
		RustDeskPath: exe,
		RustDeskEnv:  []string{"REMOTEHUB_FAKE_MODE=rustdesk", "FAKE_EXIT_AFTER_MS=50", "FAKE_EXIT_CODE=3"},
	}
	runnerFail := shell.NewRunner(ctrlCfg, h.opClient, launcherFailExit)
	runnerFail.PollInterval = 15 * time.Millisecond
	sNonZero, err := runnerFail.ConnectAndWait(ctx, shell.ConnectRequest{
		DeviceID:    "dev-win-1",
		Mode:        model.ModeSupport,
		Permissions: model.Permissions{View: true},
	})
	if err != nil {
		t.Fatalf("unexpected error on ConnectAndWait exit 3: %v", err)
	}
	if sNonZero.State != model.SessionStateFailed {
		t.Fatalf("expected failed on non-zero client exit, got %+v", sNonZero)
	}

	// Scenario 9: ticket replay -> ticket_used.
	sReplay, _ := h.opClient.CreateSession(ctx, hubclient.CreateSessionRequest{DeviceID: "dev-win-1", Mode: model.ModeSupport})
	_, _ = h.opClient.PrepareSession(ctx, sReplay.SessionID)
	for time.Now().Before(time.Now().Add(2 * time.Second)) {
		cur, _ := h.opClient.GetSession(ctx, sReplay.SessionID)
		if cur.State == model.SessionStateApproved {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if _, err := h.opClient.StartSession(ctx, sReplay.SessionID); err != nil {
		t.Fatalf("first start: %v", err)
	}
	if _, err := h.opClient.StartSession(ctx, sReplay.SessionID); err == nil {
		t.Fatalf("expected ticket_used on second start")
	} else {
		var apiErr *hubclient.APIStatusError
		if !errors.As(err, &apiErr) || apiErr.Body.Error != model.ErrTicketUsed {
			t.Fatalf("expected ticket_used, got %v", err)
		}
	}

	// Scenario 8: keepalive lost -> failed(keepalive_lost) & lease released.
	h.clock.Advance(35 * time.Second)
	h.broker.Sweep()
	sLost, _ := h.opClient.GetSession(ctx, sReplay.SessionID)
	if sLost.State != model.SessionStateFailed || sLost.ErrorCode != model.ErrKeepaliveLost {
		t.Fatalf("expected keepalive_lost, got %+v", sLost)
	}
	// Agent receives release_session and drops lease
	for time.Now().Before(time.Now().Add(2 * time.Second)) {
		if len(lm.ActiveLeases()) == 0 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	// Re-register/heartbeat so device is online again after clock jump
	_, _ = ag.HeartbeatOnce(ctx)

	// Scenario 10: Sunshine offline -> high_fps 409 mode_unavailable with reasons.
	fs.mu.Lock()
	fs.running = false
	fs.mu.Unlock()
	_, _ = ag.HeartbeatOnce(ctx)
	_, err = h.opClient.CreateSession(ctx, hubclient.CreateSessionRequest{
		DeviceID:     "dev-win-1",
		Mode:         model.ModeHighFPS,
		RequestedFPS: 120,
	})
	if err == nil {
		t.Fatalf("expected mode_unavailable when sunshine offline")
	}
	var apiErr *hubclient.APIStatusError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusConflict || apiErr.Body.Error != model.ErrModeUnavailable || !slices.Contains(apiErr.Body.Reasons, model.ErrUpstreamNotRunning) {
		t.Fatalf("expected 409 mode_unavailable with upstream_not_running, got %v", err)
	}

	// Scenario 5: Target denied -> failed(target_denied).
	agDeny, lmDeny, agentCliDeny := h.enrollAgent("dev-deny", sunClient, false, "", "")
	registerBaseDevice(t, agDeny, agentCliDeny)
	startAgentPoller(ctx, agDeny, agentCliDeny)
	sDeny, err := h.opClient.CreateSession(ctx, hubclient.CreateSessionRequest{DeviceID: "dev-deny", Mode: model.ModeSupport})
	if err != nil {
		t.Fatalf("create deny session: %v", err)
	}
	_, _ = h.opClient.PrepareSession(ctx, sDeny.SessionID)
	for time.Now().Before(time.Now().Add(2 * time.Second)) {
		cur, _ := h.opClient.GetSession(ctx, sDeny.SessionID)
		if cur.State == model.SessionStateFailed {
			sDeny = cur
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if sDeny.State != model.SessionStateFailed || sDeny.ErrorCode != model.ErrTargetDenied || len(lmDeny.ActiveLeases()) != 0 {
		t.Fatalf("expected target_denied and no leases, got state=%s err=%s leases=%d", sDeny.State, sDeny.ErrorCode, len(lmDeny.ActiveLeases()))
	}

	// Scenario 6: Revoke device -> create session returns device_revoked & agent token rejected.
	if _, err := h.opClient.RevokeDevice(ctx, "dev-win-1"); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if _, err := h.opClient.CreateSession(ctx, hubclient.CreateSessionRequest{DeviceID: "dev-win-1", Mode: model.ModeSupport}); err == nil {
		t.Fatalf("expected device_revoked on CreateSession")
	} else if !errors.As(err, &apiErr) || apiErr.Body.Error != model.ErrDeviceRevoked {
		t.Fatalf("expected device_revoked, got %v", err)
	}
	if _, err := agentCli.Heartbeat(ctx, "dev-win-1", hubclient.HeartbeatRequest{Online: true}); err == nil {
		t.Fatalf("expected revoked agent token to be rejected")
	} else if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for revoked agent token, got %v", err)
	}
}
