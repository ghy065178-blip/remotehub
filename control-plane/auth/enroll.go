package auth

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type EnrollmentCode struct {
	Code      string    `json:"code"`
	CreatedBy string    `json:"created_by"`
	ExpiresAt time.Time `json:"expires_at"`
	Used      bool      `json:"used"`
}

type EnrollmentStore struct {
	mu    sync.Mutex
	path  string
	now   func() time.Time
	codes map[string]EnrollmentCode
}

func NewEnrollmentStore(path string, now func() time.Time) (*EnrollmentStore, error) {
	if now == nil {
		now = time.Now
	}
	es := &EnrollmentStore{
		path:  path,
		now:   now,
		codes: make(map[string]EnrollmentCode),
	}
	if err := es.load(); err != nil {
		return nil, err
	}
	return es, nil
}

func (es *EnrollmentStore) load() error {
	if es.path == "" {
		return nil
	}
	raw, err := os.ReadFile(es.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(raw) == 0 {
		return nil
	}
	var list []EnrollmentCode
	if err := json.Unmarshal(raw, &list); err != nil {
		return err
	}
	for _, c := range list {
		es.codes[c.Code] = c
	}
	return nil
}

func (es *EnrollmentStore) saveLocked() error {
	if es.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(es.path), 0o755); err != nil {
		return err
	}
	list := make([]EnrollmentCode, 0, len(es.codes))
	for _, c := range es.codes {
		list = append(list, c)
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(es.path), "enroll-*.tmp")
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
	return os.Rename(tmpName, es.path)
}

func (es *EnrollmentStore) Create(createdBy string, ttl time.Duration) (EnrollmentCode, error) {
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	es.mu.Lock()
	defer es.mu.Unlock()
	c := EnrollmentCode{
		Code:      "enr_" + RandomHex(12),
		CreatedBy: createdBy,
		ExpiresAt: es.now().UTC().Add(ttl),
	}
	es.codes[c.Code] = c
	if err := es.saveLocked(); err != nil {
		return EnrollmentCode{}, err
	}
	return c, nil
}

func (es *EnrollmentStore) Redeem(code string) error {
	es.mu.Lock()
	defer es.mu.Unlock()
	c, ok := es.codes[code]
	if !ok {
		return errors.New("invalid_enrollment_code")
	}
	if c.Used {
		return errors.New("enrollment_code_used")
	}
	if es.now().UTC().After(c.ExpiresAt) {
		return errors.New("enrollment_code_expired")
	}
	c.Used = true
	es.codes[code] = c
	return es.saveLocked()
}
