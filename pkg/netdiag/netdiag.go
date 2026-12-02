package netdiag

import (
	"context"
	"encoding/json"
	"os/exec"
	"time"

	"remotehub/host-agent/capability-probe"
	"remotehub/pkg/bootstrap"
	"remotehub/pkg/model"
)

type Report struct {
	LANIPv4                 []string `json:"lan_ipv4"`
	PublicIPv6              []string `json:"public_ipv6"`
	OverlayIPs              []string `json:"overlay_ips"`
	HasPublicIPv6           bool     `json:"has_public_ipv6"`
	HasOverlay              bool     `json:"has_overlay"`
	TailscaleInstalled      bool     `json:"tailscale_installed"`
	TailscaleBackendState   string   `json:"tailscale_backend_state,omitempty"`
	TailscaleSelfIP         string   `json:"tailscale_self_ip,omitempty"`
	RecommendedCrossNetPath string   `json:"recommended_cross_net_path"` // ipv6_direct, tailscale_wireguard, rustdesk_relay_only
	HighFPSCrossNetReady    bool     `json:"high_fps_cross_net_ready"`
	SummaryCN               string   `json:"summary_cn"`
	GuidanceCN              []string `json:"guidance_cn"`
}

func BuildReport(netInfo model.NetworkInfo, tsInstalled bool, tsState, tsSelfIP string) Report {
	r := Report{
		TailscaleInstalled:    tsInstalled,
		TailscaleBackendState: tsState,
		TailscaleSelfIP:       tsSelfIP,
	}
	for _, a := range netInfo.Addresses {
		switch a.Kind {
		case "lan4":
			r.LANIPv4 = append(r.LANIPv4, a.IP)
		case "ipv6":
			r.PublicIPv6 = append(r.PublicIPv6, a.IP)
		case "wireguard":
			r.OverlayIPs = append(r.OverlayIPs, a.IP)
		}
	}
	if tsSelfIP != "" && !contains(r.OverlayIPs, tsSelfIP) {
		r.OverlayIPs = append(r.OverlayIPs, tsSelfIP)
	}
	r.HasPublicIPv6 = len(r.PublicIPv6) > 0
	r.HasOverlay = len(r.OverlayIPs) > 0
	r.HighFPSCrossNetReady = r.HasPublicIPv6 || r.HasOverlay

	switch {
	case r.HasPublicIPv6 && r.HasOverlay:
		r.RecommendedCrossNetPath = "ipv6_direct"
		r.SummaryCN = "本机同时具备公网 IPv6 与 Tailscale/WireGuard 虚拟组网，支持办公室↔宿舍跨网原画高刷（144Hz/30M+ 需满足被控端上行带宽 ≥ 38 Mbps）"
	case r.HasPublicIPv6:
		r.RecommendedCrossNetPath = "ipv6_direct"
		r.SummaryCN = "本机已获得公网 IPv6，跨网高刷新可优先尝试 IPv6 点对点直连（无需云服务器中继）"
	case r.HasOverlay:
		r.RecommendedCrossNetPath = "tailscale_wireguard"
		r.SummaryCN = "本机已接入 Tailscale/WireGuard 虚拟内网，跨不同网络可直接走加密 P2P 隧道开启 Sunshine/Moonlight 原画高刷"
	default:
		r.RecommendedCrossNetPath = "rustdesk_relay_only"
		r.SummaryCN = "暂未检测到公网 IPv6 或 Tailscale/WireGuard 虚拟网段：普通远程协助可走 RustDesk 穿透/中继；如需跨网 144Hz 原画高刷，请安装并登录 Tailscale 或开启 IPv6"
	}

	r.GuidanceCN = []string{
		"原画 30 Mbps / 144Hz 需被控端上传带宽 ≥ 38 Mbps，且两端网络打洞直连（同城延迟建议 < 25 ms）。",
		"144Hz / 165Hz / 240Hz 需被控端真实显示器或虚拟显示器驱动支持对应刷新率，且使用 HEVC / AV1 硬件编码。",
		"办公室/宿舍跨网建议两端登录同一 Tailscale 账号（免费 P2P 组网），无需购买高带宽中继服务器。",
	}
	return r
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func Diagnose(ctx context.Context, extraWG []string) Report {
	dev := probe.Probe(ctx, probe.Options{ExtraWGCIDRs: extraWG})
	tsPath, tsOK := bootstrap.LocateTailscale()
	tsState := ""
	tsIP := ""
	if tsOK {
		cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		if out, err := exec.CommandContext(cctx, tsPath, "status", "--json").Output(); err == nil {
			var parsed struct {
				BackendState string   `json:"BackendState"`
				TailscaleIPs []string `json:"TailscaleIPs"`
			}
			if json.Unmarshal(out, &parsed) == nil {
				tsState = parsed.BackendState
				if len(parsed.TailscaleIPs) > 0 {
					tsIP = parsed.TailscaleIPs[0]
				}
			}
		}
	}
	return BuildReport(dev.Network, tsOK, tsState, tsIP)
}
