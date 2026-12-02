package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"remotehub/host-agent/moonlight-adapter"
	"remotehub/host-agent/rustdesk-adapter"
)

const (
	PinnedRustDeskVersion  = "1.5.3"
	PinnedSunshineVersion  = "v2026.914.233613"
	PinnedMoonlightVersion = "v6.2.0"
)

type ComponentStatus struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Version     string `json:"version"`
	Role        string `json:"role"` // support, high_fps_host, high_fps_controller, cross_network
	License     string `json:"license"`
	Installed   bool   `json:"installed"`
	Path        string `json:"path,omitempty"`
	DownloadURL string `json:"download_url"`
	InstallHint string `json:"install_hint"`
}

type EnvironmentReport struct {
	OS         string            `json:"os"`
	Arch       string            `json:"arch"`
	AllReady   bool              `json:"all_ready"`
	Components []ComponentStatus `json:"components"`
}

type InspectOptions struct {
	RustDeskPath  string
	SunshinePath  string
	MoonlightPath string
}

type InstallStep struct {
	Component string   `json:"component"`
	Label     string   `json:"label"`
	Bin       string   `json:"bin"`
	Args      []string `json:"args"`
}

func LocateTailscale() (string, bool) {
	candidates := []string{"tailscale"}
	switch runtime.GOOS {
	case "darwin":
		candidates = append(candidates, "/Applications/Tailscale.app/Contents/MacOS/Tailscale")
	case "windows":
		candidates = append(candidates, `C:\Program Files\Tailscale\tailscale.exe`)
	}
	for _, c := range candidates {
		if c == "tailscale" {
			if p, err := exec.LookPath(c); err == nil {
				return p, true
			}
			continue
		}
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c, true
		}
	}
	return "", false
}

func Inspect(opts InspectOptions) EnvironmentReport {
	rdPath, rdOK := rustdesk.Locate(opts.RustDeskPath)
	sunPath, sunOK := moonlight.LocateSunshine(opts.SunshinePath)
	mlPath, mlOK := moonlight.LocateMoonlight(opts.MoonlightPath)
	tsPath, tsOK := LocateTailscale()

	comps := []ComponentStatus{
		{
			Name:        "rustdesk",
			DisplayName: "RustDesk（通用远程协助与中继穿透引擎）",
			Version:     PinnedRustDeskVersion,
			Role:        "support",
			License:     "AGPL-3.0-only",
			Installed:   rdOK,
			Path:        rdPath,
			DownloadURL: "https://github.com/rustdesk/rustdesk/releases/tag/" + PinnedRustDeskVersion,
			InstallHint: installHint(runtime.GOOS, "rustdesk"),
		},
		{
			Name:        "sunshine",
			DisplayName: "Sunshine（原画 30M+ / 144Hz–240Hz 被控端编码引擎）",
			Version:     PinnedSunshineVersion,
			Role:        "high_fps_host",
			License:     "GPL-3.0-only",
			Installed:   sunOK,
			Path:        sunPath,
			DownloadURL: "https://github.com/LizardByte/Sunshine/releases/tag/" + PinnedSunshineVersion,
			InstallHint: installHint(runtime.GOOS, "sunshine"),
		},
		{
			Name:        "moonlight",
			DisplayName: "Moonlight（原画高刷新硬件解码控制端）",
			Version:     PinnedMoonlightVersion,
			Role:        "high_fps_controller",
			License:     "GPL-3.0-only",
			Installed:   mlOK,
			Path:        mlPath,
			DownloadURL: "https://github.com/moonlight-stream/moonlight-qt/releases/tag/" + PinnedMoonlightVersion,
			InstallHint: installHint(runtime.GOOS, "moonlight"),
		},
		{
			Name:        "tailscale",
			DisplayName: "Tailscale（零服务器异地 P2P 虚拟局域网，可选）",
			Version:     "official",
			Role:        "cross_network",
			License:     "BSD-3-Clause",
			Installed:   tsOK,
			Path:        tsPath,
			DownloadURL: "https://tailscale.com/download",
			InstallHint: installHint(runtime.GOOS, "tailscale"),
		},
	}

	return EnvironmentReport{
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		AllReady:   rdOK && sunOK && mlOK,
		Components: comps,
	}
}

func installHint(goos, comp string) string {
	switch goos {
	case "windows":
		switch comp {
		case "rustdesk":
			return "winget install --id RustDesk.RustDesk --exact --silent"
		case "sunshine":
			return "winget install --id LizardByte.Sunshine --exact --silent"
		case "moonlight":
			return "winget install --id MoonlightGameStreamingProject.Moonlight --exact --silent"
		case "tailscale":
			return "winget install --id Tailscale.Tailscale --exact --silent"
		}
	case "darwin":
		switch comp {
		case "rustdesk":
			return "brew install --cask rustdesk"
		case "sunshine":
			return "brew install lizardbyte/homebrew/sunshine"
		case "moonlight":
			return "brew install --cask moonlight"
		case "tailscale":
			return "brew install --cask tailscale"
		}
	}
	return "请从官方发布页下载对应平台固定版本"
}

// BuildInstallPlan produces structured, non-shell commands to install missing sidecar engines
// for the selected role ("host", "controller", or "both").
func BuildInstallPlan(goos, role string, includeTailscale bool) ([]InstallStep, error) {
	if role == "" {
		role = "both"
	}
	needRustDesk := true
	needSunshine := role == "host" || role == "both"
	needMoonlight := role == "controller" || role == "both"

	var steps []InstallStep
	switch goos {
	case "windows":
		if needRustDesk {
			steps = append(steps, InstallStep{
				Component: "rustdesk",
				Label:     "安装 RustDesk " + PinnedRustDeskVersion,
				Bin:       "winget",
				Args:      []string{"install", "--id", "RustDesk.RustDesk", "--exact", "--silent", "--accept-package-agreements", "--accept-source-agreements"},
			})
		}
		if needSunshine {
			steps = append(steps, InstallStep{
				Component: "sunshine",
				Label:     "安装 Sunshine " + PinnedSunshineVersion,
				Bin:       "winget",
				Args:      []string{"install", "--id", "LizardByte.Sunshine", "--exact", "--silent", "--accept-package-agreements", "--accept-source-agreements"},
			})
		}
		if needMoonlight {
			steps = append(steps, InstallStep{
				Component: "moonlight",
				Label:     "安装 Moonlight " + PinnedMoonlightVersion,
				Bin:       "winget",
				Args:      []string{"install", "--id", "MoonlightGameStreamingProject.Moonlight", "--exact", "--silent", "--accept-package-agreements", "--accept-source-agreements"},
			})
		}
		if includeTailscale {
			steps = append(steps, InstallStep{
				Component: "tailscale",
				Label:     "安装 Tailscale 异地组网",
				Bin:       "winget",
				Args:      []string{"install", "--id", "Tailscale.Tailscale", "--exact", "--silent", "--accept-package-agreements", "--accept-source-agreements"},
			})
		}
	case "darwin":
		if needRustDesk {
			steps = append(steps, InstallStep{
				Component: "rustdesk",
				Label:     "安装 RustDesk " + PinnedRustDeskVersion,
				Bin:       "brew",
				Args:      []string{"install", "--cask", "rustdesk"},
			})
		}
		if needSunshine {
			steps = append(steps, InstallStep{
				Component: "sunshine",
				Label:     "安装 Sunshine " + PinnedSunshineVersion,
				Bin:       "brew",
				Args:      []string{"install", "lizardbyte/homebrew/sunshine"},
			})
		}
		if needMoonlight {
			steps = append(steps, InstallStep{
				Component: "moonlight",
				Label:     "安装 Moonlight " + PinnedMoonlightVersion,
				Bin:       "brew",
				Args:      []string{"install", "--cask", "moonlight"},
			})
		}
		if includeTailscale {
			steps = append(steps, InstallStep{
				Component: "tailscale",
				Label:     "安装 Tailscale 异地组网",
				Bin:       "brew",
				Args:      []string{"install", "--cask", "tailscale"},
			})
		}
	default:
		return nil, fmt.Errorf("auto-bootstrap unsupported on %s", goos)
	}
	return steps, nil
}

func ExecuteStep(ctx context.Context, step InstallStep) (string, error) {
	if step.Bin == "" {
		return "", errors.New("empty command binary")
	}
	if _, err := exec.LookPath(step.Bin); err != nil {
		return "", fmt.Errorf("未找到包管理器 %s，请先手动安装或从官方发布页下载", step.Bin)
	}
	cmd := exec.CommandContext(ctx, step.Bin, step.Args...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}
