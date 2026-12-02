package moonlight

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"remotehub/pkg/model"
)

var validPinRe = regexp.MustCompile(`^\d{4}$`)

type HighFPSPreset struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	FPS         int    `json:"fps"`
	BitrateKbps int64  `json:"bitrate_kbps"`
	Codec       string `json:"codec,omitempty"`
	YUV444      bool   `json:"yuv444,omitempty"`
}

var Presets = map[string]HighFPSPreset{
	"1080p60":  {Name: "1080p60", Label: "1080p / 60 Hz (12 Mbps)", Width: 1920, Height: 1080, FPS: 60, BitrateKbps: 12000},
	"1080p120": {Name: "1080p120", Label: "1080p / 120 Hz (30 Mbps 原画)", Width: 1920, Height: 1080, FPS: 120, BitrateKbps: 30000, Codec: "HEVC"},
	"1080p144": {Name: "1080p144", Label: "1080p / 144 Hz (30 Mbps 原画)", Width: 1920, Height: 1080, FPS: 144, BitrateKbps: 30000, Codec: "HEVC"},
	"1080p240": {Name: "1080p240", Label: "1080p / 240 Hz (40 Mbps 超高刷)", Width: 1920, Height: 1080, FPS: 240, BitrateKbps: 40000, Codec: "HEVC"},
	"1440p144": {Name: "1440p144", Label: "2K 1440p / 144 Hz (40 Mbps 原画)", Width: 2560, Height: 1440, FPS: 144, BitrateKbps: 40000, Codec: "HEVC"},
	"1440p165": {Name: "1440p165", Label: "2K 1440p / 165 Hz (50 Mbps 超高刷)", Width: 2560, Height: 1440, FPS: 165, BitrateKbps: 50000, Codec: "HEVC"},
	"4k120":    {Name: "4k120", Label: "4K 2160p / 120 Hz (60 Mbps 原画)", Width: 3840, Height: 2160, FPS: 120, BitrateKbps: 60000, Codec: "HEVC"},
}

type StreamOptions struct {
	Host               string
	App                string
	Width              int
	Height             int
	FPS                int
	BitrateKbps        int64
	DisplayMode        string
	Codec              string
	YUV444             bool
	HDR                bool
	PerformanceOverlay bool
}

func LocateMoonlight(override string) (string, bool) {
	if override != "" {
		if st, err := os.Stat(override); err == nil && !st.IsDir() {
			return override, true
		}
		return "", false
	}
	prof, err := LoadMoonlightProfile()
	if err != nil {
		return "", false
	}
	candidate := prof.DefaultPaths[runtime.GOOS]
	if candidate == "" {
		return "", false
	}
	if !strings.ContainsAny(candidate, `/\`) {
		if resolved, err := exec.LookPath(candidate); err == nil {
			return resolved, true
		}
		return "", false
	}
	if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
		return candidate, true
	}
	return "", false
}

func ensureSafeHost(host string, forbidden []string) error {
	norm := normalizePeerAddr(host)
	if norm == "" {
		return errors.New("moonlight host is required")
	}
	for _, f := range forbidden {
		if normalizePeerAddr(f) == norm {
			return fmt.Errorf("%s: forbidden relay host %q cannot be used for moonlight", model.ErrNoDirectPath, host)
		}
	}
	return nil
}

func PairSpec(host, pin string, forbidden []string) ([]string, error) {
	if err := ensureSafeHost(host, forbidden); err != nil {
		return nil, err
	}
	if !validPinRe.MatchString(pin) {
		return nil, fmt.Errorf("%s: pin must be 4 numeric digits", model.ErrPairingFailed)
	}
	prof, err := LoadMoonlightProfile()
	if err != nil {
		return nil, err
	}
	if !prof.PairSupported {
		return nil, errors.New("cli_pair_unsupported")
	}
	pinFlag := prof.Args["pin"]
	if pinFlag == "" {
		pinFlag = "--pin"
	}
	return []string{prof.PairAction, host, pinFlag, pin}, nil
}

func StreamSpec(host, app string, width, height, fps int, bitrateKbps int64, displayMode, codec string, forbidden []string) ([]string, error) {
	return StreamSpecOptions(StreamOptions{
		Host:        host,
		App:         app,
		Width:       width,
		Height:      height,
		FPS:         fps,
		BitrateKbps: bitrateKbps,
		DisplayMode: displayMode,
		Codec:       codec,
	}, forbidden)
}

// StreamSpecOptions builds verified moonlight-qt v6.2.0 CLI flags supporting up to 480 Hz,
// up to 500 Mbps, HEVC/AV1/H.264, YUV 4:4:4 (crisp text), HDR, and performance overlay.
func StreamSpecOptions(opts StreamOptions, forbidden []string) ([]string, error) {
	if err := ensureSafeHost(opts.Host, forbidden); err != nil {
		return nil, err
	}
	app := opts.App
	if app == "" {
		app = "Desktop"
	}
	width, height := opts.Width, opts.Height
	if width <= 0 {
		width = 1920
	}
	if height <= 0 {
		height = 1080
	}
	fps := opts.FPS
	if fps <= 0 {
		fps = 60
	}
	if fps < 10 || fps > 480 {
		return nil, fmt.Errorf("fps %d out of moonlight-qt supported range [10, 480]", fps)
	}
	bitrateKbps := opts.BitrateKbps
	if bitrateKbps <= 0 {
		bitrateKbps = 12000
	}
	if bitrateKbps < 500 || bitrateKbps > 500000 {
		return nil, fmt.Errorf("bitrate %d Kbps out of moonlight-qt supported range [500, 500000]", bitrateKbps)
	}
	displayMode := opts.DisplayMode
	if displayMode == "" {
		displayMode = "fullscreen"
	}

	prof, err := LoadMoonlightProfile()
	if err != nil {
		return nil, err
	}
	args := []string{
		prof.StreamAction,
		opts.Host,
		app,
		prof.Args["resolution"], fmt.Sprintf("%dx%d", width, height),
		prof.Args["fps"], strconv.Itoa(fps),
		prof.Args["bitrate_kbps"], strconv.FormatInt(bitrateKbps, 10),
		prof.Args["display_mode"], displayMode,
	}
	if opts.Codec != "" && prof.Args["video_codec"] != "" {
		args = append(args, prof.Args["video_codec"], opts.Codec)
	}
	if opts.YUV444 && prof.Args["yuv444"] != "" {
		args = append(args, prof.Args["yuv444"])
	}
	if opts.HDR && prof.Args["hdr"] != "" {
		args = append(args, prof.Args["hdr"])
	}
	if opts.PerformanceOverlay && prof.Args["performance_overlay"] != "" {
		args = append(args, prof.Args["performance_overlay"])
	}
	return args, nil
}

func QuitSpec(host string, forbidden []string) ([]string, error) {
	if err := ensureSafeHost(host, forbidden); err != nil {
		return nil, err
	}
	prof, err := LoadMoonlightProfile()
	if err != nil {
		return nil, err
	}
	return []string{prof.QuitAction, host}, nil
}
