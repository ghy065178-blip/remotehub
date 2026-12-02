//go:build darwin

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
	if out, err := runCmd(ctx, 5*time.Second, "sw_vers", "-productVersion"); err == nil {
		osVer = strings.TrimSpace(out)
	} else {
		caps.ProbeErrors = append(caps.ProbeErrors, "sw_vers: "+err.Error())
	}

	if spOut, err := runCmd(ctx, 20*time.Second, "system_profiler", "SPDisplaysDataType", "-json"); err == nil {
		parsed := ParseDarwinDisplaysJSON([]byte(spOut))
		caps.Displays = parsed.Displays
		caps.MaxWidth = parsed.MaxWidth
		caps.MaxHeight = parsed.MaxHeight
		caps.MaxFPS = parsed.MaxFPS
		caps.HardwareEncoder = parsed.HardwareEncoder
		caps.EncoderName = parsed.EncoderName
		caps.Codecs = parsed.Codecs
		caps.ProbeErrors = append(caps.ProbeErrors, parsed.Errors...)
	} else {
		caps.ProbeErrors = append(caps.ProbeErrors, "system_profiler: "+err.Error())
	}

	return osVer, caps
}

func runCmd(ctx context.Context, timeout time.Duration, name string, args ...string) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	out, err := exec.CommandContext(cctx, name, args...).Output()
	return string(out), err
}
