package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"remotehub/pkg/model"
)

const (
	RoleOperator   = "operator"
	RoleAgent      = "agent"
	RoleCapability = "capability"
)

type Claims struct {
	Sub       string `json:"sub"`
	Role      string `json:"role"`
	DeviceID  string `json:"device_id,omitempty"`
	SessionID string `json:"session_id,omitempty"`
	Scope     string `json:"scope,omitempty"`
	Exp       int64  `json:"exp"`
	Nonce     string `json:"nonce"`
}

type TokenManager struct {
	secret []byte
	now    func() time.Time
}

func LoadOrCreateSecret(path string) ([]byte, error) {
	if raw, err := os.ReadFile(path); err == nil {
		trimmed := strings.TrimSpace(string(raw))
		if b, err := hex.DecodeString(trimmed); err == nil && len(b) >= 32 {
			return b, nil
		}
	}
	var sec [32]byte
	if _, err := rand.Read(sec[:]); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, []byte(hex.EncodeToString(sec[:])+"\n"), 0o600); err != nil {
		return nil, err
	}
	return sec[:], nil
}

func NewTokenManager(secret []byte, now func() time.Time) *TokenManager {
	if now == nil {
		now = time.Now
	}
	cp := make([]byte, len(secret))
	copy(cp, secret)
	return &TokenManager{secret: cp, now: now}
}

func RandomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (tm *TokenManager) Sign(c Claims, ttl time.Duration) (string, error) {
	if c.Nonce == "" {
		c.Nonce = RandomHex(12)
	}
	if c.Exp == 0 && ttl > 0 {
		c.Exp = tm.now().Add(ttl).Unix()
	}
	payload, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, tm.secret)
	mac.Write([]byte(enc))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return enc + "." + sig, nil
}

func (tm *TokenManager) Verify(token string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return Claims{}, errors.New(model.ErrUnauthorized)
	}
	mac := hmac.New(sha256.New, tm.secret)
	mac.Write([]byte(parts[0]))
	expectedSig := mac.Sum(nil)

	gotSig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || !hmac.Equal(gotSig, expectedSig) {
		return Claims{}, errors.New(model.ErrUnauthorized)
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Claims{}, errors.New(model.ErrUnauthorized)
	}
	var c Claims
	if err := json.Unmarshal(payload, &c); err != nil {
		return Claims{}, errors.New(model.ErrUnauthorized)
	}
	if c.Exp > 0 && tm.now().Unix() > c.Exp {
		return Claims{}, errors.New(model.ErrUnauthorized)
	}
	return c, nil
}

type OneTimeTicketStore struct {
	mu   sync.Mutex
	used map[string]int64
	now  func() time.Time
}

func NewOneTimeTicketStore(now func() time.Time) *OneTimeTicketStore {
	if now == nil {
		now = time.Now
	}
	return &OneTimeTicketStore{
		used: make(map[string]int64),
		now:  now,
	}
}

func (s *OneTimeTicketStore) Redeem(nonce string, exp int64) error {
	if nonce == "" {
		return errors.New(model.ErrUnauthorized)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	nowUnix := s.now().Unix()
	for k, e := range s.used {
		if e > 0 && e < nowUnix {
			delete(s.used, k)
		}
	}
	if _, exists := s.used[nonce]; exists {
		return errors.New(model.ErrTicketUsed)
	}
	s.used[nonce] = exp
	return nil
}
