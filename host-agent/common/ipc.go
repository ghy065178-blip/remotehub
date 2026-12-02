package common

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"remotehub/pkg/model"
)

type LocalStatusProvider func() map[string]any
type LocalRevokeHook func(sessionID string) error

type IPCHandler struct {
	token  string
	status LocalStatusProvider
	revoke LocalRevokeHook
	mux    *http.ServeMux
}

func LoadOrCreateIPCToken(path string) (string, error) {
	if raw, err := os.ReadFile(path); err == nil {
		tok := strings.TrimSpace(string(raw))
		if tok != "" {
			return tok, nil
		}
	}
	var b [24]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	tok := hex.EncodeToString(b[:])
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(tok+"\n"), 0o600); err != nil {
		return "", err
	}
	return tok, nil
}

func NewIPCHandler(token string, status LocalStatusProvider, revoke LocalRevokeHook) *IPCHandler {
	h := &IPCHandler{
		token:  token,
		status: status,
		revoke: revoke,
		mux:    http.NewServeMux(),
	}
	h.mux.HandleFunc("GET /local/status", h.handleStatus)
	h.mux.HandleFunc("POST /local/sessions/{id}/revoke", h.handleRevoke)
	return h
}

func (h *IPCHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	auth := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if h.token == "" || subtle.ConstantTimeCompare([]byte(auth), []byte(h.token)) != 1 {
		writeIPCJSON(w, http.StatusUnauthorized, model.APIError{Error: model.ErrUnauthorized})
		return
	}
	h.mux.ServeHTTP(w, r)
}

func (h *IPCHandler) handleStatus(w http.ResponseWriter, r *http.Request) {
	var data map[string]any
	if h.status != nil {
		data = h.status()
	} else {
		data = map[string]any{"status": "ok"}
	}
	writeIPCJSON(w, http.StatusOK, data)
}

func (h *IPCHandler) handleRevoke(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("id")
	if sessionID == "" {
		writeIPCJSON(w, http.StatusBadRequest, model.APIError{Error: model.ErrInvalidRequest})
		return
	}
	if h.revoke != nil {
		if err := h.revoke(sessionID); err != nil {
			writeIPCJSON(w, http.StatusInternalServerError, model.APIError{Error: "revoke_failed", Detail: err.Error()})
			return
		}
	}
	writeIPCJSON(w, http.StatusOK, map[string]any{
		"session_id": sessionID,
		"revoked":    true,
		"reason":     model.ErrTargetRevoked,
	})
}

func writeIPCJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
