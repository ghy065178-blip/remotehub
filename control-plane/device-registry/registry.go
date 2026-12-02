package registry

import (
	"errors"
	"sort"
	"sync"
	"time"

	"remotehub/pkg/model"
)

var (
	ErrNotFound = errors.New(model.ErrDeviceNotFound)
	ErrRevoked  = errors.New(model.ErrDeviceRevoked)
)

type HeartbeatInput struct {
	Online              bool
	RustDesk            model.RustDeskStatus
	Sunshine            model.SunshineStatus
	Capabilities        *model.Capabilities
	Network             *model.NetworkInfo
	Leases              []model.Lease
	LastPermissionError string
}

type Registry struct {
	mu        sync.RWMutex
	store     Store
	now       func() time.Time
	onlineTTL time.Duration
	devices   map[string]model.DeviceRecord
}

func New(store Store, now func() time.Time, onlineTTL time.Duration) (*Registry, error) {
	if store == nil {
		store = NewMemoryStore()
	}
	if now == nil {
		now = time.Now
	}
	if onlineTTL <= 0 {
		onlineTTL = 30 * time.Second
	}
	loaded, err := store.Load()
	if err != nil {
		return nil, err
	}
	return &Registry{
		store:     store,
		now:       now,
		onlineTTL: onlineTTL,
		devices:   loaded,
	}, nil
}

func normalizeDevice(d model.DeviceRecord) model.DeviceRecord {
	if d.RustDesk.Installed == "" {
		d.RustDesk.Installed = model.TriUnknown
	}
	if d.Sunshine.Installed == "" {
		d.Sunshine.Installed = model.TriUnknown
	}
	if d.Capabilities.HardwareEncoder == "" {
		d.Capabilities.HardwareEncoder = model.TriUnknown
	}
	if d.Capabilities.HDR == "" {
		d.Capabilities.HDR = model.TriUnknown
	}
	return d
}

func (r *Registry) enrich(d model.DeviceRecord, req *model.ModeRequest) model.DeviceRecord {
	now := r.now()
	d = normalizeDevice(d)
	d.Online = !d.Revoked && !d.LastHeartbeat.IsZero() && now.Sub(d.LastHeartbeat) <= r.onlineTTL
	if len(d.Leases) > 0 {
		active := make([]model.Lease, 0, len(d.Leases))
		for _, l := range d.Leases {
			if l.State == model.LeaseStateReleased {
				continue
			}
			if !l.ExpiresAt.IsZero() && !now.Before(l.ExpiresAt) {
				continue
			}
			active = append(active, l)
		}
		d.Leases = active
	}
	d.Modes = model.EvaluateModes(d, req)
	return d
}

func (r *Registry) Register(d model.DeviceRecord) (model.DeviceRecord, error) {
	if d.DeviceID == "" {
		return model.DeviceRecord{}, errors.New(model.ErrInvalidRequest)
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	if existing, ok := r.devices[d.DeviceID]; ok && existing.Revoked {
		return model.DeviceRecord{}, ErrRevoked
	}
	d = normalizeDevice(d)
	d.LastHeartbeat = r.now().UTC()
	d.Revoked = false
	r.devices[d.DeviceID] = d
	if err := r.store.Save(r.devices); err != nil {
		return model.DeviceRecord{}, err
	}
	return r.enrich(d, nil), nil
}

func (r *Registry) Heartbeat(deviceID string, hb HeartbeatInput) (model.DeviceRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	d, ok := r.devices[deviceID]
	if !ok {
		return model.DeviceRecord{}, ErrNotFound
	}
	if d.Revoked {
		return model.DeviceRecord{}, ErrRevoked
	}
	d.LastHeartbeat = r.now().UTC()
	d.RustDesk = hb.RustDesk
	d.Sunshine = hb.Sunshine
	if hb.Capabilities != nil {
		d.Capabilities = *hb.Capabilities
	}
	if hb.Network != nil {
		d.Network = *hb.Network
	}
	if hb.Leases != nil {
		d.Leases = append([]model.Lease(nil), hb.Leases...)
	}
	if hb.LastPermissionError != "" {
		d.LastPermissionError = hb.LastPermissionError
	}
	d = normalizeDevice(d)
	r.devices[deviceID] = d
	if err := r.store.Save(r.devices); err != nil {
		return model.DeviceRecord{}, err
	}
	return r.enrich(d, nil), nil
}

func (r *Registry) UpdateCapabilities(deviceID string, caps model.Capabilities) (model.DeviceRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	d, ok := r.devices[deviceID]
	if !ok {
		return model.DeviceRecord{}, ErrNotFound
	}
	if d.Revoked {
		return model.DeviceRecord{}, ErrRevoked
	}
	d.Capabilities = caps
	d = normalizeDevice(d)
	r.devices[deviceID] = d
	if err := r.store.Save(r.devices); err != nil {
		return model.DeviceRecord{}, err
	}
	return r.enrich(d, nil), nil
}

func (r *Registry) Get(deviceID string, req *model.ModeRequest) (model.DeviceRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, ok := r.devices[deviceID]
	if !ok {
		return model.DeviceRecord{}, ErrNotFound
	}
	return r.enrich(d, req), nil
}

func (r *Registry) List(req *model.ModeRequest) []model.DeviceRecord {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]model.DeviceRecord, 0, len(r.devices))
	for _, d := range r.devices {
		out = append(out, r.enrich(d, req))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].DeviceID < out[j].DeviceID
	})
	return out
}

func (r *Registry) Revoke(deviceID string) (model.DeviceRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	d, ok := r.devices[deviceID]
	if !ok {
		return model.DeviceRecord{}, ErrNotFound
	}
	d.Revoked = true
	d.Online = false
	r.devices[deviceID] = d
	if err := r.store.Save(r.devices); err != nil {
		return model.DeviceRecord{}, err
	}
	return r.enrich(d, nil), nil
}
