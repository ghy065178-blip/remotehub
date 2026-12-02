package broker

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"remotehub/control-plane/audit"
	"remotehub/control-plane/auth"
	"remotehub/control-plane/device-registry"
	"remotehub/pkg/hubclient"
	"remotehub/pkg/model"
)

type BrokerError struct {
	StatusCode     int
	Code           string
	Detail         string
	Reasons        []string
	AvailableModes map[string]model.ModeAvailability
}

func (e *BrokerError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Detail)
	}
	return e.Code
}

type pendingPIN struct {
	pin       string
	expiresAt time.Time
}

type Broker struct {
	mu              sync.RWMutex
	storePath       string
	registry        *registry.Registry
	tokens          *auth.TokenManager
	tickets         *auth.OneTimeTicketStore
	audit           *audit.Logger
	now             func() time.Time
	commands        *CommandQueue
	sessions        map[string]model.SessionRecord
	ticketIssued    map[string]bool
	pendingPINs     map[string]pendingPIN
	forbiddenHosts  []string
	extraLANSubnets []string
	extraWGCIDRs    []string
}

type Options struct {
	StorePath       string
	Registry        *registry.Registry
	Tokens          *auth.TokenManager
	Audit           *audit.Logger
	Now             func() time.Time
	ForbiddenHosts  []string
	ExtraLANSubnets []string
	ExtraWGCIDRs    []string
}

func New(opts Options) (*Broker, error) {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	b := &Broker{
		storePath:       opts.StorePath,
		registry:        opts.Registry,
		tokens:          opts.Tokens,
		tickets:         auth.NewOneTimeTicketStore(nowFn),
		audit:           opts.Audit,
		now:             nowFn,
		sessions:        make(map[string]model.SessionRecord),
		ticketIssued:    make(map[string]bool),
		pendingPINs:     make(map[string]pendingPIN),
		forbiddenHosts:  append([]string(nil), opts.ForbiddenHosts...),
		extraLANSubnets: append([]string(nil), opts.ExtraLANSubnets...),
		extraWGCIDRs:    append([]string(nil), opts.ExtraWGCIDRs...),
	}
	b.commands = NewCommandQueue(nowFn, b.onCommandsPolled)
	if err := b.load(); err != nil {
		return nil, err
	}
	return b, nil
}

func (b *Broker) load() error {
	if b.storePath == "" {
		return nil
	}
	raw, err := os.ReadFile(b.storePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(raw) == 0 {
		return nil
	}
	var list []model.SessionRecord
	if err := json.Unmarshal(raw, &list); err != nil {
		return err
	}
	for _, s := range list {
		b.sessions[s.SessionID] = s
	}
	return nil
}

func (b *Broker) saveLocked() error {
	if b.storePath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(b.storePath), 0o755); err != nil {
		return err
	}
	list := make([]model.SessionRecord, 0, len(b.sessions))
	for _, s := range b.sessions {
		list = append(list, s)
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(b.storePath), "sessions-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	_ = tmp.Chmod(0o600)
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, b.storePath)
}

func (b *Broker) Commands() *CommandQueue {
	return b.commands
}

func (b *Broker) onCommandsPolled(cmds []model.AgentCommand) {
	b.mu.Lock()
	defer b.mu.Unlock()
	changed := false
	now := b.now().UTC()
	for _, cmd := range cmds {
		if cmd.Type != "prepare_session" {
			continue
		}
		s, ok := b.sessions[cmd.SessionID]
		if !ok || s.State != model.SessionStatePreparing {
			continue
		}
		if err := Transition(&s, model.SessionStateAwaitingTargetConfirmation); err == nil {
			s.UpdatedAt = now
			b.sessions[s.SessionID] = s
			changed = true
		}
	}
	if changed {
		_ = b.saveLocked()
	}
}

func parseRes(res string) (int, int) {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(res)), "x")
	if len(parts) != 2 {
		return 1920, 1080
	}
	w, err1 := strconv.Atoi(parts[0])
	h, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || w <= 0 || h <= 0 {
		return 1920, 1080
	}
	return w, h
}

func generateFourDigitPIN() string {
	n, err := rand.Int(rand.Reader, big.NewInt(10000))
	if err != nil {
		return "0000"
	}
	return fmt.Sprintf("%04d", n.Int64())
}

func (b *Broker) hasBusySessionLocked(deviceID, excludeSessionID string) bool {
	for _, s := range b.sessions {
		if s.DeviceID != deviceID || s.SessionID == excludeSessionID {
			continue
		}
		switch s.State {
		case model.SessionStateAwaitingTargetConfirmation, model.SessionStateApproved, model.SessionStateActive:
			return true
		}
	}
	return false
}

func (b *Broker) CreateSession(operator string, req hubclient.CreateSessionRequest) (model.SessionRecord, error) {
	if req.DeviceID == "" || (req.Mode != model.ModeSupport && req.Mode != model.ModeHighFPS) {
		return model.SessionRecord{}, &BrokerError{StatusCode: 400, Code: model.ErrInvalidRequest, Detail: "device_id and valid mode required"}
	}

	modeReq := &model.ModeRequest{
		RequestedFPS:        req.RequestedFPS,
		ControllerAddresses: req.ControllerAddresses,
		ForbiddenHosts:      b.forbiddenHosts,
		ExtraLANSubnets:     b.extraLANSubnets,
		ExtraWGSubnets:      b.extraWGCIDRs,
	}
	dev, err := b.registry.Get(req.DeviceID, modeReq)
	if err != nil {
		if errors.Is(err, registry.ErrNotFound) {
			return model.SessionRecord{}, &BrokerError{StatusCode: 404, Code: model.ErrDeviceNotFound}
		}
		return model.SessionRecord{}, err
	}
	if dev.Revoked {
		return model.SessionRecord{}, &BrokerError{StatusCode: 403, Code: model.ErrDeviceRevoked}
	}

	modes := dev.Modes
	avail := modes[req.Mode]
	if !avail.Available {
		return model.SessionRecord{}, &BrokerError{
			StatusCode:     409,
			Code:           model.ErrModeUnavailable,
			Detail:         strings.Join(avail.Reasons, ","),
			Reasons:        avail.Reasons,
			AvailableModes: modes,
		}
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	if b.hasBusySessionLocked(req.DeviceID, "") {
		return model.SessionRecord{}, &BrokerError{StatusCode: 409, Code: model.ErrDisplayBusy}
	}
	for _, l := range dev.Leases {
		if l.State == model.LeaseStateHeld || l.State == model.LeaseStatePending {
			return model.SessionRecord{}, &BrokerError{StatusCode: 409, Code: model.ErrDisplayBusy}
		}
	}
	if req.Mode == model.ModeSupport && dev.Sunshine.Streaming {
		return model.SessionRecord{}, &BrokerError{StatusCode: 409, Code: model.ErrDisplayBusy, Detail: "sunshine_streaming"}
	}

	now := b.now().UTC()
	adapter := "rustdesk"
	networkPath := "unknown"
	targetHostIP := ""
	pairRequired := false
	pairedName := ""

	if req.Mode == model.ModeHighFPS {
		adapter = "moonlight"
		if len(req.ControllerAddresses) > 0 {
			p, ip, perr := model.SelectPathWithConfig(req.ControllerAddresses, dev.Network.Addresses, b.forbiddenHosts, b.extraLANSubnets, b.extraWGCIDRs)
			if perr != nil {
				return model.SessionRecord{}, &BrokerError{StatusCode: 409, Code: model.ErrNoDirectPath}
			}
			networkPath = p
			targetHostIP = ip
		} else {
			// Fall back to first non-forbidden address when controller addresses were not provided.
			p, ip, perr := model.SelectPathWithConfig(dev.Network.Addresses, dev.Network.Addresses, b.forbiddenHosts, b.extraLANSubnets, b.extraWGCIDRs)
			if perr != nil {
				return model.SessionRecord{}, &BrokerError{StatusCode: 409, Code: model.ErrNoDirectPath}
			}
			networkPath = p
			targetHostIP = ip
		}
		ctrlLabel := req.ControllerName
		if ctrlLabel == "" {
			ctrlLabel = req.ControllerDeviceID
		}
		if ctrlLabel == "" {
			ctrlLabel = "controller"
		}
		pairedName = "remotehub-" + ctrlLabel
		pairRequired = !slices.Contains(dev.Sunshine.PairedClients, pairedName)
	}

	displayID := req.RequestedDisplayID
	if displayID == "" {
		displayID = "display-1"
	}
	res := req.RequestedResolution
	if res == "" {
		res = "1920x1080"
	}
	fps := req.RequestedFPS
	if fps <= 0 {
		fps = 60
	}
	bitrate := req.RequestedBitrateBPS
	if bitrate <= 0 {
		bitrate = 12000000
	}

	sess := model.SessionRecord{
		SessionID:           "sess-" + auth.RandomHex(8),
		DeviceID:            req.DeviceID,
		ControllerDeviceID:  req.ControllerDeviceID,
		ControllerName:      req.ControllerName,
		ControllerAddresses: req.ControllerAddresses,
		Mode:                req.Mode,
		State:               model.SessionStateNew,
		RequestedDisplayID:  displayID,
		RequestedResolution: res,
		RequestedFPS:        fps,
		RequestedBitrateBPS: bitrate,
		RequestedCodec:      req.RequestedCodec,
		RequestedYUV444:     req.RequestedYUV444,
		RequestedHDR:        req.RequestedHDR,
		PerformanceOverlay:  req.PerformanceOverlay,
		Permissions:         req.Permissions,
		Adapter:             adapter,
		NetworkPath:         networkPath,
		TargetHostIP:        targetHostIP,
		CreatedBy:           operator,
		CreatedAt:           now,
		ExpiresAt:           now.Add(10 * time.Minute),
		UpdatedAt:           now,
		PairRequired:        pairRequired,
		PairedClientName:    pairedName,
	}
	b.sessions[sess.SessionID] = sess
	if err := b.saveLocked(); err != nil {
		return model.SessionRecord{}, err
	}
	b.recordAudit("session_created", sess, "")
	return sess, nil
}

func (b *Broker) PrepareSession(sessionID string) (model.SessionRecord, error) {
	b.mu.Lock()
	sess, ok := b.sessions[sessionID]
	if !ok {
		b.mu.Unlock()
		return model.SessionRecord{}, &BrokerError{StatusCode: 404, Code: "session_not_found"}
	}
	if err := Transition(&sess, model.SessionStatePreparing); err != nil {
		b.mu.Unlock()
		return model.SessionRecord{}, &BrokerError{StatusCode: 409, Code: model.ErrInvalidTransition}
	}
	now := b.now().UTC()
	sess.UpdatedAt = now
	b.sessions[sessionID] = sess
	_ = b.saveLocked()
	b.mu.Unlock()

	capTok, err := b.tokens.Sign(auth.Claims{
		Sub:       sess.DeviceID,
		Role:      auth.RoleCapability,
		DeviceID:  sess.DeviceID,
		SessionID: sess.SessionID,
		Scope:     "prepare_session",
	}, 2*time.Minute)
	if err != nil {
		return model.SessionRecord{}, err
	}

	perms := sess.Permissions
	b.commands.Enqueue(model.AgentCommand{
		CommandID:       "cmd-" + auth.RandomHex(6),
		Type:            "prepare_session",
		DeviceID:        sess.DeviceID,
		SessionID:       sess.SessionID,
		Mode:            sess.Mode,
		DisplayID:       sess.RequestedDisplayID,
		ControllerName:  sess.ControllerName,
		Permissions:     &perms,
		CapabilityToken: capTok,
		ExpiresAt:       now.Add(2 * time.Minute),
	})
	b.recordAudit("session_preparing", sess, "")
	return sess, nil
}

func (b *Broker) ApproveSession(deviceID, sessionID string, req hubclient.ApproveSessionRequest) (model.SessionRecord, error) {
	b.mu.Lock()
	sess, ok := b.sessions[sessionID]
	if !ok {
		b.mu.Unlock()
		return model.SessionRecord{}, &BrokerError{StatusCode: 404, Code: "session_not_found"}
	}
	if sess.DeviceID != deviceID {
		b.mu.Unlock()
		return model.SessionRecord{}, &BrokerError{StatusCode: 403, Code: model.ErrForbidden}
	}
	if sess.State == model.SessionStatePreparing {
		_ = Transition(&sess, model.SessionStateAwaitingTargetConfirmation)
	}
	if sess.State != model.SessionStateAwaitingTargetConfirmation {
		b.mu.Unlock()
		return model.SessionRecord{}, &BrokerError{StatusCode: 409, Code: model.ErrInvalidTransition}
	}

	now := b.now().UTC()
	sess.UpdatedAt = now
	if !req.Approved {
		_ = Transition(&sess, model.SessionStateFailed)
		code := req.ErrorCode
		if code == "" {
			code = model.ErrTargetDenied
		}
		sess.ErrorCode = code
		sess.ErrorDetail = req.ErrorDetail
		sess.EndedAt = &now
		b.sessions[sessionID] = sess
		_ = b.saveLocked()
		b.mu.Unlock()
		b.recordAudit("session_denied", sess, sess.ErrorDetail)
		return sess, nil
	}

	if err := Transition(&sess, model.SessionStateApproved); err != nil {
		b.mu.Unlock()
		return model.SessionRecord{}, &BrokerError{StatusCode: 409, Code: model.ErrInvalidTransition}
	}
	sess.LeaseID = req.LeaseID
	b.sessions[sessionID] = sess
	_ = b.saveLocked()

	var pinCmd *model.AgentCommand
	if sess.Mode == model.ModeHighFPS && sess.PairRequired {
		pin := generateFourDigitPIN()
		b.pendingPINs[sessionID] = pendingPIN{
			pin:       pin,
			expiresAt: now.Add(60 * time.Second),
		}
		var expectedIPs []string
		for _, a := range sess.ControllerAddresses {
			expectedIPs = append(expectedIPs, a.IP)
		}
		capTok, _ := b.tokens.Sign(auth.Claims{
			Sub:       sess.DeviceID,
			Role:      auth.RoleCapability,
			DeviceID:  sess.DeviceID,
			SessionID: sess.SessionID,
			Scope:     "submit_pin",
		}, 90*time.Second)
		pinCmd = &model.AgentCommand{
			CommandID:       "cmd-" + auth.RandomHex(6),
			Type:            "submit_pin",
			DeviceID:        sess.DeviceID,
			SessionID:       sess.SessionID,
			PIN:             pin,
			ClientName:      sess.PairedClientName,
			ExpectedClientI: expectedIPs,
			CapabilityToken: capTok,
			ExpiresAt:       now.Add(90 * time.Second),
		}
	}
	b.mu.Unlock()

	if pinCmd != nil {
		b.commands.Enqueue(*pinCmd)
	}
	b.recordAudit("session_approved", sess, "")
	return sess, nil
}

func (b *Broker) StartSession(sessionID string) (model.SessionTicket, error) {
	b.mu.Lock()
	sess, ok := b.sessions[sessionID]
	if !ok {
		b.mu.Unlock()
		return model.SessionTicket{}, &BrokerError{StatusCode: 404, Code: "session_not_found"}
	}
	if b.ticketIssued[sessionID] {
		b.mu.Unlock()
		return model.SessionTicket{}, &BrokerError{StatusCode: 409, Code: model.ErrTicketUsed}
	}
	if sess.State != model.SessionStateApproved {
		b.mu.Unlock()
		return model.SessionTicket{}, &BrokerError{StatusCode: 409, Code: model.ErrInvalidTransition}
	}

	dev, err := b.registry.Get(sess.DeviceID, nil)
	if err != nil {
		b.mu.Unlock()
		return model.SessionTicket{}, &BrokerError{StatusCode: 404, Code: model.ErrDeviceNotFound}
	}
	if dev.Revoked {
		b.mu.Unlock()
		return model.SessionTicket{}, &BrokerError{StatusCode: 403, Code: model.ErrDeviceRevoked}
	}

	now := b.now().UTC()
	if err := Transition(&sess, model.SessionStateActive); err != nil {
		b.mu.Unlock()
		return model.SessionTicket{}, &BrokerError{StatusCode: 409, Code: model.ErrInvalidTransition}
	}
	sess.StartedAt = &now
	sess.UpdatedAt = now
	b.sessions[sessionID] = sess
	b.ticketIssued[sessionID] = true

	var pin string
	if p, ok := b.pendingPINs[sessionID]; ok {
		if now.Before(p.expiresAt) {
			pin = p.pin
		}
		delete(b.pendingPINs, sessionID)
	}
	_ = b.saveLocked()
	b.mu.Unlock()

	ticketStr, err := b.tokens.Sign(auth.Claims{
		Sub:       sess.ControllerDeviceID,
		Role:      auth.RoleCapability,
		DeviceID:  sess.DeviceID,
		SessionID: sess.SessionID,
		Scope:     "session_ticket",
	}, 2*time.Minute)
	if err != nil {
		return model.SessionTicket{}, err
	}

	w, h := parseRes(sess.RequestedResolution)
	b.recordAudit("session_started", sess, "")
	return model.SessionTicket{
		Ticket:             ticketStr,
		SessionID:          sess.SessionID,
		DeviceID:           sess.DeviceID,
		Mode:               sess.Mode,
		Adapter:            sess.Adapter,
		TargetPeerID:       dev.RustDesk.PeerID,
		TargetHostIP:       sess.TargetHostIP,
		TargetHostID:       dev.Sunshine.HostID,
		NetworkPath:        sess.NetworkPath,
		PairRequired:       sess.PairRequired,
		PairingPIN:         pin,
		PairedClientName:   sess.PairedClientName,
		RequestedWidth:     w,
		RequestedHeight:    h,
		RequestedFPS:       sess.RequestedFPS,
		RequestedBitrateKB: sess.RequestedBitrateBPS / 1000,
		RequestedCodec:     sess.RequestedCodec,
		RequestedYUV444:    sess.RequestedYUV444,
		RequestedHDR:       sess.RequestedHDR,
		PerformanceOverlay: sess.PerformanceOverlay,
		ExpiresAt:          now.Add(2 * time.Minute),
	}, nil
}

func (b *Broker) RedeemTicket(ticket string) (auth.Claims, error) {
	claims, err := b.tokens.Verify(ticket)
	if err != nil {
		return auth.Claims{}, &BrokerError{StatusCode: 401, Code: model.ErrUnauthorized}
	}
	if err := b.tickets.Redeem(claims.Nonce, claims.Exp); err != nil {
		return auth.Claims{}, &BrokerError{StatusCode: 409, Code: model.ErrTicketUsed}
	}
	return claims, nil
}

func (b *Broker) PostStats(sessionID string, stats model.SessionStats) (model.SessionRecord, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	sess, ok := b.sessions[sessionID]
	if !ok {
		return model.SessionRecord{}, &BrokerError{StatusCode: 404, Code: "session_not_found"}
	}
	if IsTerminal(sess.State) {
		return model.SessionRecord{}, &BrokerError{StatusCode: 409, Code: model.ErrInvalidTransition}
	}
	now := b.now().UTC()
	sess.Stats = &stats
	if stats.NetworkPath != "" {
		sess.NetworkPath = stats.NetworkPath
	}
	sess.UpdatedAt = now
	b.sessions[sessionID] = sess
	_ = b.saveLocked()
	return sess, nil
}

func (b *Broker) StopSession(sessionID string, req hubclient.StopSessionRequest) (model.SessionRecord, error) {
	b.mu.Lock()
	sess, ok := b.sessions[sessionID]
	if !ok {
		b.mu.Unlock()
		return model.SessionRecord{}, &BrokerError{StatusCode: 404, Code: "session_not_found"}
	}
	if IsTerminal(sess.State) {
		b.mu.Unlock()
		return sess, nil
	}
	now := b.now().UTC()
	delete(b.pendingPINs, sessionID)

	if req.ErrorCode != "" || (req.ExitCode != nil && *req.ExitCode != 0) {
		_ = Transition(&sess, model.SessionStateFailed)
		if req.ErrorCode != "" {
			sess.ErrorCode = req.ErrorCode
		} else {
			sess.ErrorCode = "client_exit_nonzero"
		}
		sess.ErrorDetail = req.ErrorDetail
		sess.EndedAt = &now
	} else if sess.State == model.SessionStateNew {
		_ = Transition(&sess, model.SessionStateFailed)
		sess.ErrorCode = model.ErrTargetDenied
		sess.ErrorDetail = req.Reason
		sess.EndedAt = &now
	} else if sess.State != model.SessionStateEnding {
		_ = Transition(&sess, model.SessionStateEnding)
		sess.ErrorDetail = req.Reason
	}
	sess.UpdatedAt = now
	b.sessions[sessionID] = sess
	_ = b.saveLocked()
	b.mu.Unlock()

	b.enqueueRelease(sess, now)
	b.recordAudit("session_stop_requested", sess, sess.ErrorDetail)
	return sess, nil
}

func (b *Broker) enqueueRelease(sess model.SessionRecord, now time.Time) {
	capTok, _ := b.tokens.Sign(auth.Claims{
		Sub:       sess.DeviceID,
		Role:      auth.RoleCapability,
		DeviceID:  sess.DeviceID,
		SessionID: sess.SessionID,
		Scope:     "release_session",
	}, time.Minute)
	b.commands.Enqueue(model.AgentCommand{
		CommandID:       "cmd-" + auth.RandomHex(6),
		Type:            "release_session",
		DeviceID:        sess.DeviceID,
		SessionID:       sess.SessionID,
		DisplayID:       sess.RequestedDisplayID,
		CapabilityToken: capTok,
		ExpiresAt:       now.Add(time.Minute),
	})
}

func (b *Broker) HandleCommandResult(deviceID, cmdID string, res model.CommandResult) error {
	cmd, ok := b.commands.Lookup(cmdID)
	if !ok {
		return nil
	}
	if cmd.DeviceID != deviceID {
		return &BrokerError{StatusCode: 403, Code: model.ErrForbidden}
	}

	b.mu.Lock()
	sess, ok := b.sessions[cmd.SessionID]
	if !ok {
		b.mu.Unlock()
		return nil
	}
	now := b.now().UTC()
	switch cmd.Type {
	case "release_session":
		if sess.State == model.SessionStateEnding {
			_ = Transition(&sess, model.SessionStateEnded)
			sess.EndedAt = &now
			sess.UpdatedAt = now
			b.sessions[sess.SessionID] = sess
			_ = b.saveLocked()
			b.mu.Unlock()
			b.recordAudit("session_ended", sess, "")
			return nil
		}
	case "submit_pin":
		if !res.Success && !IsTerminal(sess.State) {
			_ = Transition(&sess, model.SessionStateFailed)
			sess.ErrorCode = res.ErrorCode
			if sess.ErrorCode == "" {
				sess.ErrorCode = model.ErrPairingFailed
			}
			sess.ErrorDetail = res.Detail
			sess.EndedAt = &now
			sess.UpdatedAt = now
			b.sessions[sess.SessionID] = sess
			_ = b.saveLocked()
			b.mu.Unlock()
			b.recordAudit("session_pairing_failed", sess, sess.ErrorDetail)
			return nil
		}
	}
	b.mu.Unlock()
	return nil
}

func (b *Broker) Sweep() int {
	b.mu.Lock()
	now := b.now().UTC()
	var toRelease []model.SessionRecord
	var toAudit []model.SessionRecord
	changed := 0

	for sid, p := range b.pendingPINs {
		if now.After(p.expiresAt) {
			delete(b.pendingPINs, sid)
		}
	}

	for id, s := range b.sessions {
		elapsed := now.Sub(s.UpdatedAt)
		switch s.State {
		case model.SessionStatePreparing:
			if elapsed > 30*time.Second {
				_ = Transition(&s, model.SessionStateFailed)
				s.ErrorCode = model.ErrAgentUnreachable
				s.EndedAt = &now
				s.UpdatedAt = now
				b.sessions[id] = s
				toAudit = append(toAudit, s)
				changed++
			}
		case model.SessionStateAwaitingTargetConfirmation:
			if elapsed > 120*time.Second {
				_ = Transition(&s, model.SessionStateFailed)
				s.ErrorCode = model.ErrConfirmationTimeout
				s.EndedAt = &now
				s.UpdatedAt = now
				b.sessions[id] = s
				toRelease = append(toRelease, s)
				toAudit = append(toAudit, s)
				changed++
			}
		case model.SessionStateApproved:
			if elapsed > 60*time.Second {
				_ = Transition(&s, model.SessionStateFailed)
				s.ErrorCode = model.ErrStartTimeout
				s.EndedAt = &now
				s.UpdatedAt = now
				b.sessions[id] = s
				toRelease = append(toRelease, s)
				toAudit = append(toAudit, s)
				changed++
			}
		case model.SessionStateActive:
			if elapsed > 30*time.Second {
				_ = Transition(&s, model.SessionStateFailed)
				s.ErrorCode = model.ErrKeepaliveLost
				s.EndedAt = &now
				s.UpdatedAt = now
				b.sessions[id] = s
				toRelease = append(toRelease, s)
				toAudit = append(toAudit, s)
				changed++
			}
		case model.SessionStateEnding:
			if elapsed > 15*time.Second {
				_ = Transition(&s, model.SessionStateEnded)
				s.ErrorCode = model.ErrLeaseReleaseUnconfirmed
				s.EndedAt = &now
				s.UpdatedAt = now
				b.sessions[id] = s
				toAudit = append(toAudit, s)
				changed++
			}
		}
	}
	if changed > 0 {
		_ = b.saveLocked()
	}
	b.mu.Unlock()

	for _, s := range toAudit {
		if s.State == model.SessionStateFailed {
			b.commands.CancelSession(s.SessionID)
		}
	}
	for _, s := range toRelease {
		b.enqueueRelease(s, now)
	}
	for _, s := range toAudit {
		b.recordAudit("session_swept_"+s.State, s, s.ErrorCode)
	}
	return changed
}

func (b *Broker) GetSession(sessionID string) (model.SessionRecord, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	s, ok := b.sessions[sessionID]
	if !ok {
		return model.SessionRecord{}, &BrokerError{StatusCode: 404, Code: "session_not_found"}
	}
	return s, nil
}

func (b *Broker) ListSessions() []model.SessionRecord {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]model.SessionRecord, 0, len(b.sessions))
	for _, s := range b.sessions {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}

func (b *Broker) recordAudit(event string, sess model.SessionRecord, summary string) {
	if b.audit == nil {
		return
	}
	fields := map[string]any{
		"session_id":    sess.SessionID,
		"device_id":     sess.DeviceID,
		"mode":          sess.Mode,
		"adapter":       sess.Adapter,
		"state":         sess.State,
		"network_path":  sess.NetworkPath,
		"started_at":    sess.StartedAt,
		"ended_at":      sess.EndedAt,
		"error_code":    sess.ErrorCode,
		"error_summary": summary,
	}
	_ = b.audit.Record(event, fields)
}
