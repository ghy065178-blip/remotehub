package registry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"remotehub/pkg/model"
)

type Store interface {
	Load() (map[string]model.DeviceRecord, error)
	Save(map[string]model.DeviceRecord) error
}

type MemoryStore struct {
	mu      sync.Mutex
	devices map[string]model.DeviceRecord
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{devices: make(map[string]model.DeviceRecord)}
}

func (m *MemoryStore) Load() (map[string]model.DeviceRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]model.DeviceRecord, len(m.devices))
	for k, v := range m.devices {
		out[k] = v
	}
	return out, nil
}

func (m *MemoryStore) Save(devices map[string]model.DeviceRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]model.DeviceRecord, len(devices))
	for k, v := range devices {
		out[k] = v
	}
	m.devices = out
	return nil
}

type FileStore struct {
	mu   sync.Mutex
	path string
}

func NewFileStore(path string) *FileStore {
	return &FileStore{path: path}
}

func (f *FileStore) Load() (map[string]model.DeviceRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	data, err := os.ReadFile(f.path)
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[string]model.DeviceRecord), nil
		}
		return nil, err
	}
	var out map[string]model.DeviceRecord
	if len(data) == 0 {
		return make(map[string]model.DeviceRecord), nil
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = make(map[string]model.DeviceRecord)
	}
	return out, nil
}

func (f *FileStore) Save(devices map[string]model.DeviceRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(devices, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(f.path), "devices-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, f.path)
}
