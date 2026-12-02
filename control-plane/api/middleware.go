package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"remotehub/control-plane/auth"
	"remotehub/control-plane/device-registry"
	"remotehub/pkg/model"
)

type ctxKey string

const claimsCtxKey ctxKey = "auth_claims"

func claimsFromContext(ctx context.Context) (auth.Claims, bool) {
	c, ok := ctx.Value(claimsCtxKey).(auth.Claims)
	return c, ok
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, errCode, detail string) {
	writeJSON(w, code, model.APIError{
		Error:  errCode,
		Detail: detail,
	})
}

func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	return ""
}

func (s *Server) authenticate(r *http.Request) (auth.Claims, bool) {
	tok := bearerToken(r)
	if tok == "" {
		return auth.Claims{}, false
	}
	if u, ok := s.users.VerifyToken(tok); ok {
		return auth.Claims{
			Sub:  u.Username,
			Role: u.Role,
		}, true
	}
	claims, err := s.tokens.Verify(tok)
	if err != nil {
		return auth.Claims{}, false
	}
	return claims, true
}

func (s *Server) requireOperator(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := s.authenticate(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, model.ErrUnauthorized, "valid operator token required")
			return
		}
		if claims.Role != auth.RoleOperator {
			writeError(w, http.StatusForbidden, model.ErrForbidden, "operator role required")
			return
		}
		ctx := context.WithValue(r.Context(), claimsCtxKey, claims)
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) requireAgent(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := s.authenticate(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, model.ErrUnauthorized, "valid agent token required")
			return
		}
		if claims.Role != auth.RoleAgent || claims.DeviceID == "" {
			writeError(w, http.StatusForbidden, model.ErrForbidden, "agent role required")
			return
		}
		if dev, err := s.registry.Get(claims.DeviceID, nil); err == nil && dev.Revoked {
			writeError(w, http.StatusForbidden, model.ErrDeviceRevoked, "device revoked")
			return
		}
		ctx := context.WithValue(r.Context(), claimsCtxKey, claims)
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) requireOperatorOrAgent(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := s.authenticate(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, model.ErrUnauthorized, "authentication required")
			return
		}
		if claims.Role == auth.RoleAgent && claims.DeviceID != "" {
			if dev, err := s.registry.Get(claims.DeviceID, nil); err == nil && dev.Revoked {
				writeError(w, http.StatusForbidden, model.ErrDeviceRevoked, "device revoked")
				return
			}
		}
		if claims.Role != auth.RoleOperator && claims.Role != auth.RoleAgent {
			writeError(w, http.StatusForbidden, model.ErrForbidden, "insufficient role")
			return
		}
		ctx := context.WithValue(r.Context(), claimsCtxKey, claims)
		next(w, r.WithContext(ctx))
	}
}

var _ = registry.ErrNotFound
