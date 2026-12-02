package broker

import (
	"context"
	"sync"
	"time"

	"remotehub/pkg/model"
)

type CommandQueue struct {
	mu       sync.Mutex
	queues   map[string][]model.AgentCommand
	waiters  map[string][]chan struct{}
	cmdIndex map[string]model.AgentCommand
	now      func() time.Time
	onPoll   func(cmds []model.AgentCommand)
}

func NewCommandQueue(now func() time.Time, onPoll func(cmds []model.AgentCommand)) *CommandQueue {
	if now == nil {
		now = time.Now
	}
	return &CommandQueue{
		queues:   make(map[string][]model.AgentCommand),
		waiters:  make(map[string][]chan struct{}),
		cmdIndex: make(map[string]model.AgentCommand),
		now:      now,
		onPoll:   onPoll,
	}
}

func (q *CommandQueue) Enqueue(cmd model.AgentCommand) {
	q.mu.Lock()
	q.queues[cmd.DeviceID] = append(q.queues[cmd.DeviceID], cmd)
	q.cmdIndex[cmd.CommandID] = cmd
	ws := q.waiters[cmd.DeviceID]
	delete(q.waiters, cmd.DeviceID)
	q.mu.Unlock()

	for _, ch := range ws {
		close(ch)
	}
}

func (q *CommandQueue) popPending(deviceID string) []model.AgentCommand {
	q.mu.Lock()
	raw := q.queues[deviceID]
	if len(raw) > 0 {
		delete(q.queues, deviceID)
	}
	q.mu.Unlock()
	now := q.now().UTC()
	var cmds []model.AgentCommand
	for _, c := range raw {
		if !c.ExpiresAt.IsZero() && now.After(c.ExpiresAt) {
			continue
		}
		cmds = append(cmds, c)
	}
	if len(cmds) > 0 && q.onPoll != nil {
		q.onPoll(cmds)
	}
	return cmds
}

func (q *CommandQueue) WaitForCommands(ctx context.Context, deviceID string, wait time.Duration) []model.AgentCommand {
	if cmds := q.popPending(deviceID); len(cmds) > 0 {
		return cmds
	}
	if wait <= 0 {
		return nil
	}

	ch := make(chan struct{})
	q.mu.Lock()
	if cmds := q.queues[deviceID]; len(cmds) > 0 {
		delete(q.queues, deviceID)
		q.mu.Unlock()
		if q.onPoll != nil {
			q.onPoll(cmds)
		}
		return cmds
	}
	q.waiters[deviceID] = append(q.waiters[deviceID], ch)
	q.mu.Unlock()

	timer := time.NewTimer(wait)
	defer timer.Stop()

	select {
	case <-ch:
		return q.popPending(deviceID)
	case <-timer.C:
		q.removeWaiter(deviceID, ch)
		return q.popPending(deviceID)
	case <-ctx.Done():
		q.removeWaiter(deviceID, ch)
		return nil
	}
}

func (q *CommandQueue) removeWaiter(deviceID string, target chan struct{}) {
	q.mu.Lock()
	defer q.mu.Unlock()
	ws := q.waiters[deviceID]
	filtered := ws[:0]
	for _, ch := range ws {
		if ch != target {
			filtered = append(filtered, ch)
		}
	}
	if len(filtered) == 0 {
		delete(q.waiters, deviceID)
	} else {
		q.waiters[deviceID] = filtered
	}
}

func (q *CommandQueue) Lookup(cmdID string) (model.AgentCommand, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	cmd, ok := q.cmdIndex[cmdID]
	return cmd, ok
}

func (q *CommandQueue) CancelSession(sessionID string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for devID, raw := range q.queues {
		filtered := raw[:0]
		for _, c := range raw {
			if c.SessionID == sessionID && c.Type == "prepare_session" {
				continue
			}
			filtered = append(filtered, c)
		}
		if len(filtered) == 0 {
			delete(q.queues, devID)
		} else {
			q.queues[devID] = filtered
		}
	}
}
