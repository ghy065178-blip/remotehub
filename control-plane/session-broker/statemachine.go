package broker

import (
	"errors"
	"slices"

	"remotehub/pkg/model"
)

var allowedTransitions = map[string][]string{
	model.SessionStateNew: {
		model.SessionStatePreparing,
		model.SessionStateFailed,
	},
	model.SessionStatePreparing: {
		model.SessionStateAwaitingTargetConfirmation,
		model.SessionStateEnding,
		model.SessionStateFailed,
	},
	model.SessionStateAwaitingTargetConfirmation: {
		model.SessionStateApproved,
		model.SessionStateEnding,
		model.SessionStateFailed,
	},
	model.SessionStateApproved: {
		model.SessionStateActive,
		model.SessionStateEnding,
		model.SessionStateFailed,
	},
	model.SessionStateActive: {
		model.SessionStateEnding,
		model.SessionStateFailed,
	},
	model.SessionStateEnding: {
		model.SessionStateEnded,
		model.SessionStateFailed,
	},
	model.SessionStateEnded:  {},
	model.SessionStateFailed: {},
}

func IsTerminal(state string) bool {
	return state == model.SessionStateEnded || state == model.SessionStateFailed
}

func CanTransition(from, to string) bool {
	targets, ok := allowedTransitions[from]
	if !ok {
		return false
	}
	return slices.Contains(targets, to)
}

func Transition(sess *model.SessionRecord, to string) error {
	if !CanTransition(sess.State, to) {
		return errors.New(model.ErrInvalidTransition)
	}
	sess.State = to
	return nil
}
