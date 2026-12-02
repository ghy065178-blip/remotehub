package model

import (
	"errors"
	"net"
	"net/netip"
	"strings"
)

const (
	PathLAN       = "lan"
	PathIPv6      = "ipv6"
	PathWireGuard = "wireguard"
)

var cgnatPrefix = netip.MustParsePrefix("100.64.0.0/10")

func normalizeHost(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if h, _, err := net.SplitHostPort(s); err == nil {
		s = h
	}
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	if addr, err := netip.ParseAddr(s); err == nil {
		return addr.Unmap().String()
	}
	return strings.ToLower(s)
}

func isForbidden(ip string, forbidden []string) bool {
	norm := normalizeHost(ip)
	if norm == "" {
		return false
	}
	for _, f := range forbidden {
		if normalizeHost(f) == norm {
			return true
		}
	}
	return false
}

func parsePrefixes(cidrs []string) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(cidrs))
	for _, raw := range cidrs {
		if p, err := netip.ParsePrefix(strings.TrimSpace(raw)); err == nil {
			out = append(out, p)
		}
	}
	return out
}

func inAnyPrefix(addr netip.Addr, prefixes []netip.Prefix) bool {
	for _, p := range prefixes {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

func isLAN4(a Address, extraLAN []netip.Prefix) (netip.Addr, bool) {
	addr, err := netip.ParseAddr(normalizeHost(a.IP))
	if err != nil || !addr.Is4() {
		return netip.Addr{}, false
	}
	if a.Kind == "wireguard" || cgnatPrefix.Contains(addr) {
		return netip.Addr{}, false
	}
	if a.Kind == "lan4" || addr.IsPrivate() || inAnyPrefix(addr, extraLAN) {
		return addr, true
	}
	return netip.Addr{}, false
}

func sameSlash24(a, b netip.Addr) bool {
	if !a.Is4() || !b.Is4() {
		return false
	}
	ab := a.As4()
	bb := b.As4()
	return ab[0] == bb[0] && ab[1] == bb[1] && ab[2] == bb[2]
}

func isGlobalIPv6(a Address) (netip.Addr, bool) {
	addr, err := netip.ParseAddr(normalizeHost(a.IP))
	if err != nil || !addr.Is6() {
		return netip.Addr{}, false
	}
	if addr.IsLoopback() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsMulticast() || addr.IsPrivate() {
		return netip.Addr{}, false
	}
	return addr, addr.IsGlobalUnicast()
}

func isWireGuardAddr(a Address, extraWG []netip.Prefix) (netip.Addr, bool) {
	addr, err := netip.ParseAddr(normalizeHost(a.IP))
	if err != nil {
		return netip.Addr{}, false
	}
	if a.Kind == "wireguard" || cgnatPrefix.Contains(addr) || inAnyPrefix(addr, extraWG) {
		return addr, true
	}
	return netip.Addr{}, false
}

// SelectPath picks the best direct network path for Sunshine/Moonlight (lan > ipv6 > wireguard),
// discarding any address matching forbidden (e.g. hbbr relay hosts).
func SelectPath(controller, device []Address, forbidden []string) (string, string, error) {
	return SelectPathWithConfig(controller, device, forbidden, nil, nil)
}

func SelectPathWithConfig(controller, device []Address, forbidden, extraLANRaw, extraWGRaw []string) (string, string, error) {
	extraLAN := parsePrefixes(extraLANRaw)
	extraWG := parsePrefixes(extraWGRaw)

	allowedDevice := make([]Address, 0, len(device))
	for _, d := range device {
		if isForbidden(d.IP, forbidden) {
			continue
		}
		allowedDevice = append(allowedDevice, d)
	}

	// 1. LAN: same /24 IPv4 or matching configured LAN subnet
	for _, c := range controller {
		ca, cok := isLAN4(c, extraLAN)
		if !cok {
			continue
		}
		for _, d := range allowedDevice {
			da, dok := isLAN4(d, extraLAN)
			if !dok {
				continue
			}
			if sameSlash24(ca, da) {
				return PathLAN, da.String(), nil
			}
			for _, p := range extraLAN {
				if p.Contains(ca) && p.Contains(da) {
					return PathLAN, da.String(), nil
				}
			}
		}
	}

	// 2. IPv6 global unicast
	for _, c := range controller {
		if _, ok := isGlobalIPv6(c); !ok {
			continue
		}
		for _, d := range allowedDevice {
			if da, ok := isGlobalIPv6(d); ok {
				return PathIPv6, da.String(), nil
			}
		}
	}

	// 3. WireGuard / virtual overlay network (prefer IPv4 over IPv6 ULA since Sunshine defaults to IPv4)
	for _, wantV4 := range []bool{true, false} {
		for _, c := range controller {
			ca, ok := isWireGuardAddr(c, extraWG)
			if !ok || ca.Is4() != wantV4 {
				continue
			}
			for _, d := range allowedDevice {
				if da, ok := isWireGuardAddr(d, extraWG); ok && da.Is4() == wantV4 {
					return PathWireGuard, da.String(), nil
				}
			}
		}
	}

	return "", "", errors.New(ErrNoDirectPath)
}
