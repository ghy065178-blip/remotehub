//go:build windows

package common

import (
	"context"
	"os"
	"os/exec"
	"strings"
)

type OSConfirmer struct{}

func NewOSConfirmer() Confirmer {
	return &OSConfirmer{}
}

func (c *OSConfirmer) Confirm(ctx context.Context, p SessionPrompt) (bool, error) {
	msg := FormatPromptText(p)
	script := `Add-Type -AssemblyName PresentationFramework; $r = [System.Windows.MessageBox]::Show($env:REMOTEHUB_CONFIRM_MSG, 'RemoteHub', 'YesNo', 'Question'); Write-Output $r`
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command", script)
	cmd.Env = append(os.Environ(), "REMOTEHUB_CONFIRM_MSG="+msg)
	out, err := cmd.Output()
	if err != nil {
		return false, err
	}
	return strings.EqualFold(strings.TrimSpace(string(out)), "Yes"), nil
}
