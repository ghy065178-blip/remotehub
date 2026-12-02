package common

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"remotehub/pkg/model"
)

type LeaseManager struct {
	mu           sync.Mutex
	statePath    string
	now          func() time.Time
	leases       map[string]model.Lease
	ExternalBusy func(displayID string) (bool, string)
}

func NewLeaseManager(statePath string, now func() time.Time) (*LeaseManager, error) {
	if now == nil {
		now = time.Now
	}
	lm := &LeaseManager{
		statePath: statePath,
		now:       now,
		leases:    make(map[string]model.Lease),
	}
	if err := lm.load(); err != nil {
		return nil, err
	}
	lm.Sweep()
	return lm, nil
}

func newLeaseID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return "lease-" + hex.EncodeToString(b[:])
}

func (lm *LeaseManager) load() error {
	if lm.statePath == "" {
		return nil
	}
	raw, err := os.ReadFile(lm.statePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(raw) == 0 {
		return nil
	}
	var list []model.Lease
	if err := json.Unmarshal(raw, &list); err != nil {
		return err
	}
	now := lm.now()
	for _, l := range list {
		if l.State == model.LeaseStateReleased {
			continue
		}
		if !l.ExpiresAt.IsZero() && !now.Before(l.ExpiresAt) {
			continue
		}
		lm.leases[l.LeaseID] = l
	}
	return nil
}

func (lm *LeaseManager) saveLocked() error {
	if lm.statePath == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(lm.statePath), 0o755); err != nil {
		return err
	}
	list := make([]model.Lease, 0, len(lm.leases))
	for _, l := range lm.leases {
		if l.State != model.LeaseStateReleased {
			list = append(list, l)
		}
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(lm.statePath), "lease-*.tmp")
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
	return os.Rename(tmpName, lm.statePath)
}

func (lm *LeaseManager) sweepLocked(now time.Time) int {
	changed := 0
	for id, l := range lm.leases {
		if l.State == model.LeaseStateReleased {
			continue
		}
		if !l.ExpiresAt.IsZero() && !now.Before(l.ExpiresAt) {
			t := now.UTC()
			l.State = model.LeaseStateReleased
			l.ReleasedAt = &t
			lm.leases[id] = l
			changed++
		}
	}
	return changed
}

func (lm *LeaseManager) Sweep() int {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	changed := lm.sweepLocked(lm.now())
	if changed > 0 {
		_ = lm.saveLocked()
	}
	return changed
}

func (lm *LeaseManager) Acquire(displayID, sessionID, mode string, ttl time.Duration) (model.Lease, error) {
	if displayID == "" {
		displayID = "display-1"
	}
	if ttl <= 0 {
		ttl = 2 * time.Minute
	}
	lm.mu.Lock()
	defer lm.mu.Unlock()

	now := lm.now().UTC()
	lm.sweepLocked(now)

	if lm.ExternalBusy != nil {
		if busy, reason := lm.ExternalBusy(displayID); busy {
			return model.Lease{}, fmt.Errorf("%s: %s", model.ErrDisplayBusy, reason)
		}
	}

	for _, existing := range lm.leases {
		if existing.State == model.LeaseStateReleased {
			continue
		}
		if existing.OwnerSessionID == sessionID {
			return existing, nil
		}
		// Single active host capture lease in v1 (concurrent multi-display sessions deferred).
		return model.Lease{}, fmt.Errorf("%s: held by session %s", model.ErrDisplayBusy, existing.OwnerSessionID)
	}

	l := model.Lease{
		LeaseID:        newLeaseID(),
		DisplayID:      displayID,
		OwnerSessionID: sessionID,
		Mode:           mode,
		State:          model.LeaseStatePending,
		AcquiredAt:     now,
		ExpiresAt:      now.Add(ttl),
	}
	lm.leases[l.LeaseID] = l
	if err := lm.saveLocked(); err != nil {
		return model.Lease{}, err
	}
	return l, nil
}

func (lm *LeaseManager) Confirm(leaseID string, ttl time.Duration) (model.Lease, error) {
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	lm.mu.Lock()
	defer lm.mu.Unlock()
	now := lm.now().UTC()
	lm.sweepLocked(now)

	l, ok := lm.leases[leaseID]
	if !ok || l.State == model.LeaseStateReleased {
		return model.Lease{}, errors.New("lease_not_found_or_released")
	}
	l.State = model.LeaseStateHeld
	l.ExpiresAt = now.Add(ttl)
	lm.leases[leaseID] = l
	if err := lm.saveLocked(); err != nil {
		return model.Lease{}, err
	}
	return l, nil
}

func (lm *LeaseManager) Renew(leaseID string, ttl time.Duration) (model.Lease, error) {
	if ttl <= 0 {
		ttl = 2 * time.Minute
	}
	lm.mu.Lock()
	defer lm.mu.Unlock()
	now := lm.now().UTC()
	lm.sweepLocked(now)

	l, ok := lm.leases[leaseID]
	if !ok || l.State == model.LeaseStateReleased {
		return model.Lease{}, errors.New("lease_not_found_or_released")
	}
	l.ExpiresAt = now.Add(ttl)
	lm.leases[leaseID] = l
	if err := lm.saveLocked(); err != nil {
		return model.Lease{}, err
	}
	return l, nil
}

func (lm *LeaseManager) Release(leaseID string) (model.Lease, error) {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	l, ok := lm.leases[leaseID]
	if !ok {
		return model.Lease{}, errors.New("lease_not_found")
	}
	if l.State != model.LeaseStateReleased {
		t := lm.now().UTC()
		l.State = model.LeaseStateReleased
		l.ReleasedAt = &t
		lm.leases[leaseID] = l
		if err := lm.saveLocked(); err != nil {
			return model.Lease{}, err
		}
	}
	return l, nil
}

func (lm *LeaseManager) ReleaseBySession(sessionID string) bool {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	released := false
	for id, l := range lm.leases {
		if l.OwnerSessionID == sessionID && l.State != model.LeaseStateReleased {
			t := lm.now().UTC()
			l.State = model.LeaseStateReleased
			l.ReleasedAt = &t
			lm.leases[id] = l
			released = true
		}
	}
	if released {
		_ = lm.saveLocked()
	}
	return released
}

func (lm *LeaseManager) ActiveLeases() []model.Lease {
	lm.mu.Lock()
	defer lm.mu.Unlock()
	now := lm.now().UTC()
	if lm.sweepLocked(now) > 0 {
		_ = lm.saveLocked()
	}
	var out []model.Lease
	for _, l := range lm.leases {
		if l.State != model.LeaseStateReleased {
			out = append(out, l)
		}
	}
	return out
}
