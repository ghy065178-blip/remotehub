//go:build windows

package probe

import (
	"context"
	"os/exec"
	"strings"
	"time"

	"remotehub/pkg/model"
)

func probePlatform(ctx context.Context) (string, model.Capabilities) {
	caps := model.Capabilities{
		HardwareEncoder: model.TriUnknown,
		HDR:             model.TriUnknown,
	}

	osVer := ""
	if out, err := runCmd(ctx, 8*time.Second, "powershell", "-NoProfile", "-Command", "(Get-CimInstance Win32_OperatingSystem).Version"); err == nil {
		osVer = strings.TrimSpace(out)
	} else {
		caps.ProbeErrors = append(caps.ProbeErrors, "win_os_version: "+err.Error())
	}

	if out, err := runCmd(ctx, 10*time.Second, "powershell", "-NoProfile", "-Command", "Get-CimInstance Win32_VideoController | Select Name,CurrentHorizontalResolution,CurrentVerticalResolution,CurrentRefreshRate,MaxRefreshRate | ConvertTo-Json"); err == nil {
		parsed := ParseWindowsVideoJSON([]byte(out))
		caps.Displays = parsed.Displays
		caps.MaxWidth = parsed.MaxWidth
		caps.MaxHeight = parsed.MaxHeight
		caps.MaxFPS = parsed.MaxFPS
		caps.HardwareEncoder = parsed.HardwareEncoder
		caps.EncoderName = parsed.EncoderName
		caps.Codecs = parsed.Codecs
		caps.ProbeErrors = append(caps.ProbeErrors, parsed.Errors...)
	} else {
		caps.ProbeErrors = append(caps.ProbeErrors, "win_video: "+err.Error())
	}

	return osVer, caps
}

func runCmd(ctx context.Context, timeout time.Duration, name string, args ...string) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	out, err := exec.CommandContext(cctx, name, args...).Output()
	return string(out), err
}
