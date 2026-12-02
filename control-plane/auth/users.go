package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type UserRecord struct {
	Username    string `json:"username"`
	TokenSHA256 string `json:"token_sha256"`
	Role        string `json:"role"`
}

type UserStore struct {
	mu    sync.RWMutex
	path  string
	users map[string]UserRecord
}

func NewUserStore(path string) (*UserStore, error) {
	us := &UserStore{
		path:  path,
		users: make(map[string]UserRecord),
	}
	if err := us.load(); err != nil {
		return nil, err
	}
	return us, nil
}

func hashToken(tok string) string {
	sum := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(sum[:])
}

func (us *UserStore) load() error {
	if us.path == "" {
		return nil
	}
	raw, err := os.ReadFile(us.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(raw) == 0 {
		return nil
	}
	var list []UserRecord
	if err := json.Unmarshal(raw, &list); err != nil {
		return err
	}
	for _, u := range list {
		us.users[u.Username] = u
	}
	return nil
}

func (us *UserStore) saveLocked() error {
	if us.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(us.path), 0o755); err != nil {
		return err
	}
	list := make([]UserRecord, 0, len(us.users))
	for _, u := range us.users {
		list = append(list, u)
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(us.path), "users-*.tmp")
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
	return os.Rename(tmpName, us.path)
}

func (us *UserStore) AddUser(username, role string) (string, error) {
	if username == "" {
		return "", errors.New("username required")
	}
	if role == "" {
		role = RoleOperator
	}
	plain := "rh_" + RandomHex(24)
	rec := UserRecord{
		Username:    username,
		TokenSHA256: hashToken(plain),
		Role:        role,
	}
	us.mu.Lock()
	defer us.mu.Unlock()
	us.users[username] = rec
	if err := us.saveLocked(); err != nil {
		return "", err
	}
	return plain, nil
}

func (us *UserStore) VerifyToken(plain string) (UserRecord, bool) {
	if plain == "" {
		return UserRecord{}, false
	}
	h := hashToken(plain)
	us.mu.RLock()
	defer us.mu.RUnlock()
	for _, u := range us.users {
		if subtle.ConstantTimeCompare([]byte(h), []byte(u.TokenSHA256)) == 1 {
			return u, true
		}
	}
	return UserRecord{}, false
}
