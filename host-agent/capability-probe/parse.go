package probe

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"

	"remotehub/pkg/model"
)

var (
	resDimsRe    = regexp.MustCompile(`(\d{3,5})\s*[xX×]\s*(\d{3,5})`)
	resRefreshRe = regexp.MustCompile(`@\s*(\d+(?:\.\d+)?)\s*[hH][zZ]`)
)

type DarwinProbeResult struct {
	GPUName         string
	Displays        []model.Display
	MaxWidth        int
	MaxHeight       int
	MaxFPS          int
	HardwareEncoder model.Tri
	EncoderName     string
	Codecs          []string
	Errors          []string
}

func ParseDarwinDisplaysJSON(raw []byte) DarwinProbeResult {
	res := DarwinProbeResult{
		HardwareEncoder: model.TriUnknown,
		Codecs:          []string{},
	}
	var root struct {
		SPDisplaysDataType []struct {
			Name     string `json:"_name"`
			Model    string `json:"sppci_model"`
			Metal    string `json:"spdisplays_mtlgpufamily"`
			MetalSup string `json:"spdisplays_metal"`
			Displays []struct {
				Name        string `json:"_name"`
				Resolution  string `json:"_spdisplays_resolution"`
				Pixels      string `json:"_spdisplays_pixels"`
				RefreshRate string `json:"spdisplays_refresh_rate"`
				Main        string `json:"spdisplays_main"`
				DisplayID   string `json:"_spdisplays_displayID"`
			} `json:"spdisplays_ndrvs"`
		} `json:"SPDisplaysDataType"`
	}
	if err := json.Unmarshal(raw, &root); err != nil {
		res.Errors = append(res.Errors, "parse_darwin_displays: "+err.Error())
		return res
	}
	if len(root.SPDisplaysDataType) == 0 {
		res.Errors = append(res.Errors, "darwin_no_gpu_reported")
		return res
	}

	hasMetal := false
	for idx, gpu := range root.SPDisplaysDataType {
		if res.GPUName == "" {
			if gpu.Model != "" {
				res.GPUName = gpu.Model
			} else {
				res.GPUName = gpu.Name
			}
		}
		if gpu.Metal != "" || strings.Contains(strings.ToLower(gpu.MetalSup), "supported") || strings.Contains(strings.ToLower(res.GPUName), "apple") {
			hasMetal = true
		}
		for dIdx, d := range gpu.Displays {
			w, h := parseDims(d.Resolution)
			if w == 0 || h == 0 {
				w, h = parseDims(d.Pixels)
			}
			hz := parseRefresh(d.Resolution)
			if hz == 0 {
				hz = parseRefresh(d.RefreshRate)
			}
			id := d.DisplayID
			if id == "" {
				id = fmt.Sprintf("display-%d-%d", idx+1, dIdx+1)
			}
			disp := model.Display{
				ID:        id,
				Name:      d.Name,
				Width:     w,
				Height:    h,
				RefreshHz: hz,
				Primary:   d.Main == "spdisplays_yes" || len(res.Displays) == 0,
			}
			res.Displays = append(res.Displays, disp)
			if w > res.MaxWidth {
				res.MaxWidth = w
			}
			if h > res.MaxHeight {
				res.MaxHeight = h
			}
			if hz > res.MaxFPS {
				res.MaxFPS = hz
			}
		}
	}

	if hasMetal {
		res.HardwareEncoder = model.TriYes
		res.EncoderName = "videotoolbox (inferred)"
		res.Codecs = []string{"h264", "hevc"}
	}
	return res
}

type WindowsProbeResult struct {
	GPUName         string
	Displays        []model.Display
	MaxWidth        int
	MaxHeight       int
	MaxFPS          int
	HardwareEncoder model.Tri
	EncoderName     string
	Codecs          []string
	Errors          []string
}

type winVideoController struct {
	Name                        string `json:"Name"`
	CurrentHorizontalResolution *int   `json:"CurrentHorizontalResolution"`
	CurrentVerticalResolution   *int   `json:"CurrentVerticalResolution"`
	CurrentRefreshRate          *int   `json:"CurrentRefreshRate"`
	MaxRefreshRate              *int   `json:"MaxRefreshRate"`
}

func ParseWindowsVideoJSON(raw []byte) WindowsProbeResult {
	res := WindowsProbeResult{
		HardwareEncoder: model.TriUnknown,
		Codecs:          []string{},
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		res.Errors = append(res.Errors, "windows_video_empty")
		return res
	}

	var controllers []winVideoController
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal([]byte(trimmed), &controllers); err != nil {
			res.Errors = append(res.Errors, "parse_windows_video_array: "+err.Error())
			return res
		}
	} else {
		var single winVideoController
		if err := json.Unmarshal([]byte(trimmed), &single); err != nil {
			res.Errors = append(res.Errors, "parse_windows_video_object: "+err.Error())
			return res
		}
		controllers = []winVideoController{single}
	}

	for idx, c := range controllers {
		if res.GPUName == "" && c.Name != "" {
			res.GPUName = c.Name
		}
		enc, encName, codecs := inferWindowsEncoder(c.Name)
		if enc == model.TriYes {
			res.HardwareEncoder = model.TriYes
			res.EncoderName = encName
			res.Codecs = codecs
		} else if enc == model.TriNo && res.HardwareEncoder == model.TriUnknown {
			res.HardwareEncoder = model.TriNo
			res.EncoderName = encName
			res.Codecs = codecs
		}

		w, h, hz := 0, 0, 0
		if c.CurrentHorizontalResolution != nil {
			w = *c.CurrentHorizontalResolution
		}
		if c.CurrentVerticalResolution != nil {
			h = *c.CurrentVerticalResolution
		}
		if c.MaxRefreshRate != nil && *c.MaxRefreshRate > 0 {
			hz = *c.MaxRefreshRate
		} else if c.CurrentRefreshRate != nil && *c.CurrentRefreshRate > 0 {
			hz = *c.CurrentRefreshRate
		}
		if w > 0 && h > 0 {
			res.Displays = append(res.Displays, model.Display{
				ID:        fmt.Sprintf("display-%d", idx+1),
				Name:      c.Name,
				Width:     w,
				Height:    h,
				RefreshHz: hz,
				Primary:   idx == 0,
			})
		}
		if w > res.MaxWidth {
			res.MaxWidth = w
		}
		if h > res.MaxHeight {
			res.MaxHeight = h
		}
		if hz > res.MaxFPS {
			res.MaxFPS = hz
		}
	}
	return res
}

func inferWindowsEncoder(gpuName string) (model.Tri, string, []string) {
	lower := strings.ToLower(gpuName)
	switch {
	case strings.Contains(lower, "nvidia"):
		return model.TriYes, "nvenc (inferred)", []string{"h264", "hevc"}
	case strings.Contains(lower, "amd") || strings.Contains(lower, "radeon"):
		return model.TriYes, "amf (inferred)", []string{"h264", "hevc"}
	case strings.Contains(lower, "intel"):
		return model.TriYes, "quicksync (inferred)", []string{"h264", "hevc"}
	case strings.Contains(lower, "microsoft basic") || strings.Contains(lower, "hyper-v") || strings.Contains(lower, "vmware") || strings.Contains(lower, "virtual"):
		return model.TriNo, "software", []string{"h264"}
	default:
		return model.TriUnknown, "", []string{}
	}
}

func parseDims(s string) (int, int) {
	m := resDimsRe.FindStringSubmatch(s)
	if len(m) != 3 {
		return 0, 0
	}
	w, _ := strconv.Atoi(m[1])
	h, _ := strconv.Atoi(m[2])
	return w, h
}

func parseRefresh(s string) int {
	if s == "" {
		return 0
	}
	if m := resRefreshRe.FindStringSubmatch(s); len(m) == 2 {
		f, err := strconv.ParseFloat(m[1], 64)
		if err == nil && f > 0 {
			return int(f + 0.5)
		}
	}
	if f, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil && f > 0 {
		return int(f + 0.5)
	}
	return 0
}

type NetInterfaceAddr struct {
	IfaceName string
	IP        string
}

var (
	cgnatPrefix    = netip.MustParsePrefix("100.64.0.0/10")
	proxyFakeIPNet = netip.MustParsePrefix("198.18.0.0/15") // Clash/Surge fake-ip TUN range
)

func ClassifyAddresses(entries []NetInterfaceAddr, extraWGCIDRs []string) model.NetworkInfo {
	info := model.NetworkInfo{}
	var wgPrefixes []netip.Prefix
	for _, raw := range extraWGCIDRs {
		if p, err := netip.ParsePrefix(strings.TrimSpace(raw)); err == nil {
			wgPrefixes = append(wgPrefixes, p)
		}
	}

	seen := make(map[string]bool)
	for _, entry := range entries {
		addr, err := netip.ParseAddr(strings.TrimSpace(entry.IP))
		if err != nil || addr.IsLoopback() || addr.IsLinkLocalUnicast() || addr.IsMulticast() {
			continue
		}
		addr = addr.Unmap()
		if proxyFakeIPNet.Contains(addr) {
			continue
		}
		if seen[addr.String()] {
			continue
		}
		seen[addr.String()] = true

		lowerIface := strings.ToLower(entry.IfaceName)
		isWGName := strings.HasPrefix(lowerIface, "utun") ||
			strings.HasPrefix(lowerIface, "wg") ||
			strings.Contains(lowerIface, "tailscale") ||
			strings.Contains(lowerIface, "wireguard")

		inWGPrefix := cgnatPrefix.Contains(addr)
		for _, p := range wgPrefixes {
			if p.Contains(addr) {
				inWGPrefix = true
				break
			}
		}

		if isWGName || inWGPrefix {
			info.WireGuard = true
			if addr.Is4() {
				info.IPv4 = true
			}
			info.Addresses = append(info.Addresses, model.Address{IP: addr.String(), Kind: "wireguard"})
			continue
		}

		if addr.Is4() {
			info.IPv4 = true
			if addr.IsPrivate() {
				info.LAN = true
				info.Addresses = append(info.Addresses, model.Address{IP: addr.String(), Kind: "lan4"})
			}
			continue
		}

		if addr.Is6() && addr.IsGlobalUnicast() && !addr.IsPrivate() {
			info.IPv6 = true
			info.Addresses = append(info.Addresses, model.Address{IP: addr.String(), Kind: "ipv6"})
		}
	}
	return info
}
