//go:build darwin

package common

import (
	"context"
	"os/exec"
	"strings"
)

type OSConfirmer struct{}

func NewOSConfirmer() Confirmer {
	return &OSConfirmer{}
}

func (c *OSConfirmer) Confirm(ctx context.Context, p SessionPrompt) (bool, error) {
	msg := FormatPromptText(p)
	cmd := exec.CommandContext(ctx,
		"osascript",
		"-e", "on run argv",
		"-e", `display dialog (item 1 of argv) buttons {"拒绝", "允许"} default button "拒绝" giving up after 60`,
		"-e", "end run",
		msg,
	)
	out, err := cmd.Output()
	if err != nil {
		return false, err
	}
	return strings.Contains(string(out), "button returned:允许"), nil
}
