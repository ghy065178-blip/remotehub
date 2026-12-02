package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"remotehub/console"
	"remotehub/control-plane/audit"
	"remotehub/control-plane/auth"
	"remotehub/control-plane/device-registry"
	"remotehub/control-plane/session-broker"
	"remotehub/pkg/hubclient"
	"remotehub/pkg/model"
)

type Server struct {
	registry   *registry.Registry
	broker     *broker.Broker
	tokens     *auth.TokenManager
	users      *auth.UserStore
	enrollment *auth.EnrollmentStore
	audit      *audit.Logger
	mux        *http.ServeMux
}

type Config struct {
	Registry   *registry.Registry
	Broker     *broker.Broker
	Tokens     *auth.TokenManager
	Users      *auth.UserStore
	Enrollment *auth.EnrollmentStore
	Audit      *audit.Logger
}

func NewServer(cfg Config) *Server {
	s := &Server{
		registry:   cfg.Registry,
		broker:     cfg.Broker,
		tokens:     cfg.Tokens,
		users:      cfg.Users,
		enrollment: cfg.Enrollment,
		audit:      cfg.Audit,
		mux:        http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	s.mux.HandleFunc("POST /v1/enrollment-codes", s.requireOperator(s.handleCreateEnrollmentCode))
	s.mux.HandleFunc("POST /v1/enroll", s.handleEnroll)

	s.mux.HandleFunc("POST /v1/devices/register", s.requireAgent(s.handleRegisterDevice))
	s.mux.HandleFunc("POST /v1/devices/{device_id}/heartbeat", s.requireAgent(s.handleHeartbeat))
	s.mux.HandleFunc("GET /v1/devices", s.requireOperator(s.handleListDevices))
	s.mux.HandleFunc("GET /v1/devices/{device_id}", s.requireOperator(s.handleGetDevice))
	s.mux.HandleFunc("GET /v1/devices/{device_id}/capabilities", s.requireOperator(s.handleGetCapabilities))
	s.mux.HandleFunc("POST /v1/devices/{device_id}/revoke", s.requireOperator(s.handleRevokeDevice))

	s.mux.HandleFunc("GET /v1/agent/commands", s.requireAgent(s.handlePollCommands))
	s.mux.HandleFunc("POST /v1/agent/commands/{cmd_id}/result", s.requireAgent(s.handleCommandResult))

	s.mux.HandleFunc("POST /v1/sessions", s.requireOperator(s.handleCreateSession))
	s.mux.HandleFunc("POST /v1/sessions/{id}/prepare", s.requireOperator(s.handlePrepareSession))
	s.mux.HandleFunc("POST /v1/sessions/{id}/approve", s.requireAgent(s.handleApproveSession))
	s.mux.HandleFunc("POST /v1/sessions/{id}/start", s.requireOperator(s.handleStartSession))
	s.mux.HandleFunc("POST /v1/sessions/{id}/stop", s.requireOperatorOrAgent(s.handleStopSession))
	s.mux.HandleFunc("POST /v1/sessions/{id}/stats", s.requireOperatorOrAgent(s.handlePostStats))
	s.mux.HandleFunc("GET /v1/sessions/{id}", s.requireOperator(s.handleGetSession))
	s.mux.HandleFunc("GET /v1/sessions/{id}/stats", s.requireOperator(s.handleGetSessionStats))
	s.mux.HandleFunc("GET /v1/sessions", s.requireOperator(s.handleListSessions))

	s.mux.HandleFunc("GET /v1/audit", s.requireOperator(s.handleListAudit))

	s.mux.Handle("GET /", console.Handler())
}

func (s *Server) writeBrokerErr(w http.ResponseWriter, err error) {
	var be *broker.BrokerError
	if errors.As(err, &be) {
		writeJSON(w, be.StatusCode, model.APIError{
			Error:          be.Code,
			Detail:         be.Detail,
			Reasons:        be.Reasons,
			AvailableModes: be.AvailableModes,
		})
		return
	}
	writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
}

func (s *Server) handleCreateEnrollmentCode(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	ec, err := s.enrollment.Create(claims.Sub, 10*time.Minute)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, hubclient.EnrollmentCodeResponse{
		Code:      ec.Code,
		ExpiresAt: ec.ExpiresAt.Format(time.RFC3339),
	})
}

func (s *Server) handleEnroll(w http.ResponseWriter, r *http.Request) {
	var req hubclient.EnrollRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, model.ErrInvalidRequest, err.Error())
		return
	}
	if req.DeviceID == "" {
		req.DeviceID = "hub-dev-" + auth.RandomHex(6)
	}
	if err := s.enrollment.Redeem(req.Code); err != nil {
		writeError(w, http.StatusUnauthorized, model.ErrUnauthorized, err.Error())
		return
	}
	tok, err := s.tokens.Sign(auth.Claims{
		Sub:      req.DeviceID,
		Role:     auth.RoleAgent,
		DeviceID: req.DeviceID,
	}, 365*24*time.Hour)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, hubclient.EnrollResponse{
		DeviceID:    req.DeviceID,
		DeviceToken: tok,
	})
}

func (s *Server) handleRegisterDevice(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var dev model.DeviceRecord
	if err := json.NewDecoder(r.Body).Decode(&dev); err != nil {
		writeError(w, http.StatusBadRequest, model.ErrInvalidRequest, err.Error())
		return
	}
	if dev.DeviceID == "" {
		dev.DeviceID = claims.DeviceID
	}
	if dev.DeviceID != claims.DeviceID {
		writeError(w, http.StatusForbidden, model.ErrForbidden, "device_id mismatch")
		return
	}
	out, err := s.registry.Register(dev)
	if err != nil {
		if errors.Is(err, registry.ErrRevoked) {
			writeError(w, http.StatusForbidden, model.ErrDeviceRevoked, "device revoked")
			return
		}
		writeError(w, http.StatusBadRequest, model.ErrInvalidRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	deviceID := r.PathValue("device_id")
	if deviceID != claims.DeviceID {
		writeError(w, http.StatusForbidden, model.ErrForbidden, "agent may only heartbeat itself")
		return
	}
	var hb hubclient.HeartbeatRequest
	if err := json.NewDecoder(r.Body).Decode(&hb); err != nil {
		writeError(w, http.StatusBadRequest, model.ErrInvalidRequest, err.Error())
		return
	}
	out, err := s.registry.Heartbeat(deviceID, registry.HeartbeatInput{
		Online:              hb.Online,
		RustDesk:            hb.RustDesk,
		Sunshine:            hb.Sunshine,
		Capabilities:        hb.Capabilities,
		Network:             hb.Network,
		Leases:              hb.Leases,
		LastPermissionError: hb.LastPermissionError,
	})
	if err != nil {
		switch {
		case errors.Is(err, registry.ErrNotFound):
			writeError(w, http.StatusNotFound, model.ErrDeviceNotFound, "")
		case errors.Is(err, registry.ErrRevoked):
			writeError(w, http.StatusForbidden, model.ErrDeviceRevoked, "")
		default:
			writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleListDevices(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"devices": s.registry.List(nil)})
}

func (s *Server) handleGetDevice(w http.ResponseWriter, r *http.Request) {
	d, err := s.registry.Get(r.PathValue("device_id"), nil)
	if err != nil {
		writeError(w, http.StatusNotFound, model.ErrDeviceNotFound, "")
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handleGetCapabilities(w http.ResponseWriter, r *http.Request) {
	d, err := s.registry.Get(r.PathValue("device_id"), nil)
	if err != nil {
		writeError(w, http.StatusNotFound, model.ErrDeviceNotFound, "")
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handleRevokeDevice(w http.ResponseWriter, r *http.Request) {
	d, err := s.registry.Revoke(r.PathValue("device_id"))
	if err != nil {
		writeError(w, http.StatusNotFound, model.ErrDeviceNotFound, "")
		return
	}
	if s.audit != nil {
		_ = s.audit.Record("device_revoked", map[string]any{"device_id": d.DeviceID})
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handlePollCommands(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	wait := 25 * time.Second
	if raw := r.URL.Query().Get("wait"); raw != "" {
		if d, err := time.ParseDuration(raw); err == nil {
			if d > 30*time.Second {
				d = 30 * time.Second
			}
			if d < 0 {
				d = 0
			}
			wait = d
		}
	}
	cmds := s.broker.Commands().WaitForCommands(r.Context(), claims.DeviceID, wait)
	if cmds == nil {
		cmds = []model.AgentCommand{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"commands": cmds})
}

func (s *Server) handleCommandResult(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var res model.CommandResult
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		writeError(w, http.StatusBadRequest, model.ErrInvalidRequest, err.Error())
		return
	}
	if err := s.broker.HandleCommandResult(claims.DeviceID, r.PathValue("cmd_id"), res); err != nil {
		s.writeBrokerErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var req hubclient.CreateSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, model.ErrInvalidRequest, err.Error())
		return
	}
	sess, err := s.broker.CreateSession(claims.Sub, req)
	if err != nil {
		s.writeBrokerErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sess)
}

func (s *Server) handlePrepareSession(w http.ResponseWriter, r *http.Request) {
	sess, err := s.broker.PrepareSession(r.PathValue("id"))
	if err != nil {
		s.writeBrokerErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

func (s *Server) handleApproveSession(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	var req hubclient.ApproveSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, model.ErrInvalidRequest, err.Error())
		return
	}
	sess, err := s.broker.ApproveSession(claims.DeviceID, r.PathValue("id"), req)
	if err != nil {
		s.writeBrokerErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

func (s *Server) handleStartSession(w http.ResponseWriter, r *http.Request) {
	ticket, err := s.broker.StartSession(r.PathValue("id"))
	if err != nil {
		s.writeBrokerErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ticket)
}

func (s *Server) handleStopSession(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	sessID := r.PathValue("id")
	if claims.Role == auth.RoleAgent {
		cur, err := s.broker.GetSession(sessID)
		if err != nil {
			s.writeBrokerErr(w, err)
			return
		}
		if cur.DeviceID != claims.DeviceID {
			writeError(w, http.StatusForbidden, model.ErrForbidden, "cannot stop session on another device")
			return
		}
	}
	var req hubclient.StopSessionRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	sess, err := s.broker.StopSession(sessID, req)
	if err != nil {
		s.writeBrokerErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

func (s *Server) handlePostStats(w http.ResponseWriter, r *http.Request) {
	claims, _ := claimsFromContext(r.Context())
	sessID := r.PathValue("id")
	if claims.Role == auth.RoleAgent {
		cur, err := s.broker.GetSession(sessID)
		if err != nil {
			s.writeBrokerErr(w, err)
			return
		}
		if cur.DeviceID != claims.DeviceID {
			writeError(w, http.StatusForbidden, model.ErrForbidden, "device mismatch")
			return
		}
	}
	var stats model.SessionStats
	if err := json.NewDecoder(r.Body).Decode(&stats); err != nil {
		writeError(w, http.StatusBadRequest, model.ErrInvalidRequest, err.Error())
		return
	}
	sess, err := s.broker.PostStats(sessID, stats)
	if err != nil {
		s.writeBrokerErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

func (s *Server) handleGetSession(w http.ResponseWriter, r *http.Request) {
	sess, err := s.broker.GetSession(r.PathValue("id"))
	if err != nil {
		s.writeBrokerErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

func (s *Server) handleGetSessionStats(w http.ResponseWriter, r *http.Request) {
	sess, err := s.broker.GetSession(r.PathValue("id"))
	if err != nil {
		s.writeBrokerErr(w, err)
		return
	}
	if sess.Stats == nil {
		writeJSON(w, http.StatusOK, model.SessionStats{NetworkPath: sess.NetworkPath})
		return
	}
	writeJSON(w, http.StatusOK, sess.Stats)
}

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"sessions": s.broker.ListSessions()})
}

func (s *Server) handleListAudit(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	if s.audit == nil {
		writeJSON(w, http.StatusOK, map[string]any{"entries": []any{}})
		return
	}
	entries, err := s.audit.List(limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}
