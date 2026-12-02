package model

type ModeRequest struct {
	RequestedFPS        int
	ControllerAddresses []Address
	ForbiddenHosts      []string
	ExtraLANSubnets     []string
	ExtraWGSubnets      []string
}

func appendUnique(list []string, item string) []string {
	for _, existing := range list {
		if existing == item {
			return list
		}
	}
	return append(list, item)
}

func EvaluateModes(d DeviceRecord, req *ModeRequest) map[string]ModeAvailability {
	support := evaluateSupport(d)
	highFPS := evaluateHighFPS(d, req)
	return map[string]ModeAvailability{
		ModeSupport: support,
		ModeHighFPS: highFPS,
	}
}

func evaluateSupport(d DeviceRecord) ModeAvailability {
	var reasons []string
	if d.Revoked {
		reasons = appendUnique(reasons, ErrDeviceRevoked)
	}
	if !d.Online {
		reasons = appendUnique(reasons, ErrDeviceOffline)
	}
	if d.RustDesk.Installed != TriYes {
		reasons = appendUnique(reasons, ErrUpstreamNotInstalled)
	} else if !d.RustDesk.Online || d.RustDesk.PeerID == "" {
		reasons = appendUnique(reasons, ErrUpstreamNotRunning)
	}
	return ModeAvailability{
		Available: len(reasons) == 0,
		Reasons:   reasons,
	}
}

func evaluateHighFPS(d DeviceRecord, req *ModeRequest) ModeAvailability {
	var reasons []string
	var warnings []string

	if d.Revoked {
		reasons = appendUnique(reasons, ErrDeviceRevoked)
	}
	if !d.Online {
		reasons = appendUnique(reasons, ErrDeviceOffline)
	}
	if d.Platform != "windows" && d.Platform != "macos" {
		reasons = appendUnique(reasons, ErrModeUnavailable)
	}

	if d.Sunshine.Installed != TriYes {
		reasons = appendUnique(reasons, ErrUpstreamNotInstalled)
	} else if !d.Sunshine.Running || d.Sunshine.HostID == "" {
		reasons = appendUnique(reasons, ErrUpstreamNotRunning)
	}

	switch d.Capabilities.HardwareEncoder {
	case TriUnknown, "":
		reasons = appendUnique(reasons, ErrEncoderUnknown)
	case TriNo:
		warnings = appendUnique(warnings, "software_encoder_fallback")
	}

	reqFPS := 0
	if req != nil {
		reqFPS = req.RequestedFPS
	}
	if d.Capabilities.MaxFPS <= 0 {
		reasons = appendUnique(reasons, ErrRefreshUnknown)
	} else if reqFPS > 0 && reqFPS > d.Capabilities.MaxFPS {
		reasons = appendUnique(reasons, ErrDisplayRefreshInsufficient)
	}

	if req != nil && len(req.ControllerAddresses) > 0 {
		if _, _, err := SelectPathWithConfig(
			req.ControllerAddresses,
			d.Network.Addresses,
			req.ForbiddenHosts,
			req.ExtraLANSubnets,
			req.ExtraWGSubnets,
		); err != nil {
			reasons = appendUnique(reasons, ErrNoDirectPath)
		}
	} else {
		hasNet := d.Network.LAN || d.Network.IPv6 || d.Network.WireGuard
		if !hasNet {
			for _, a := range d.Network.Addresses {
				if !isForbidden(a.IP, nil) {
					if a.Kind == "lan4" || a.Kind == "ipv6" || a.Kind == "wireguard" {
						hasNet = true
						break
					}
				}
			}
		}
		if !hasNet {
			reasons = appendUnique(reasons, ErrNoDirectPath)
		}
	}

	return ModeAvailability{
		Available: len(reasons) == 0,
		Reasons:   reasons,
		Warnings:  warnings,
	}
}
