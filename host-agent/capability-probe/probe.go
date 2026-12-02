package probe

import (
	"context"
	"net"
	"os"
	"runtime"
	"time"

	"remotehub/pkg/model"
)

type Options struct {
	DeviceID     string
	Name         string
	AgentVersion string
	ExtraWGCIDRs []string
	Now          func() time.Time
}

func Probe(ctx context.Context, opts Options) model.DeviceRecord {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	name := opts.Name
	if name == "" {
		if hn, err := os.Hostname(); err == nil && hn != "" {
			name = hn
		} else {
			name = "unknown-host"
		}
	}
	agentVer := opts.AgentVersion
	if agentVer == "" {
		agentVer = "0.1.0"
	}

	platform := runtime.GOOS
	if platform == "darwin" {
		platform = "macos"
	}

	osVer, caps := probePlatform(ctx)
	caps.ProbedAt = nowFn().UTC()
	if caps.HardwareEncoder == "" {
		caps.HardwareEncoder = model.TriUnknown
	}
	if caps.HDR == "" {
		caps.HDR = model.TriUnknown
	}
	caps.HostModes = []string{model.ModeSupport, model.ModeHighFPS}
	caps.ControllerModes = []string{model.ModeSupport, model.ModeHighFPS}

	netInfo, netErrs := probeNetwork(opts.ExtraWGCIDRs)
	caps.ProbeErrors = append(caps.ProbeErrors, netErrs...)

	return model.DeviceRecord{
		DeviceID:     opts.DeviceID,
		Name:         name,
		Platform:     platform,
		OSVersion:    osVer,
		AgentVersion: agentVer,
		RustDesk: model.RustDeskStatus{
			Installed: model.TriUnknown,
		},
		Sunshine: model.SunshineStatus{
			Installed: model.TriUnknown,
		},
		Capabilities: caps,
		Network:      netInfo,
	}
}

func probeNetwork(extraWG []string) (model.NetworkInfo, []string) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return model.NetworkInfo{}, []string{"net_interfaces: " + err.Error()}
	}
	var entries []NetInterfaceAddr
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if ipNet, ok := a.(*net.IPNet); ok && ipNet.IP != nil {
				entries = append(entries, NetInterfaceAddr{
					IfaceName: iface.Name,
					IP:        ipNet.IP.String(),
				})
			}
		}
	}
	return ClassifyAddresses(entries, extraWG), nil
}
