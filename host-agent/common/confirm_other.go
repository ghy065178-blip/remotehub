//go:build !darwin && !windows

package common

import "context"

type OSConfirmer struct{}

func NewOSConfirmer() Confirmer {
	return &OSConfirmer{}
}

func (c *OSConfirmer) Confirm(ctx context.Context, p SessionPrompt) (bool, error) {
	return false, nil
}
