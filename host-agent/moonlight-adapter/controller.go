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
	Name        string
	Width       int
	Height      int
	FPS         int
	BitrateKbps int64
}

var Presets = map[string]HighFPSPreset{
	"1080p60":  {Name: "1080p60", Width: 1920, Height: 1080, FPS: 60, BitrateKbps: 12000},
	"1080p120": {Name: "1080p120", Width: 1920, Height: 1080, FPS: 120, BitrateKbps: 30000},
	"1080p144": {Name: "1080p144", Width: 1920, Height: 1080, FPS: 144, BitrateKbps: 30000},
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
	if err := ensureSafeHost(host, forbidden); err != nil {
		return nil, err
	}
	if app == "" {
		app = "Desktop"
	}
	if width <= 0 {
		width = 1920
	}
	if height <= 0 {
		height = 1080
	}
	if fps <= 0 {
		fps = 60
	}
	if bitrateKbps <= 0 {
		bitrateKbps = 12000
	}
	if displayMode == "" {
		displayMode = "fullscreen"
	}
	prof, err := LoadMoonlightProfile()
	if err != nil {
		return nil, err
	}
	args := []string{
		prof.StreamAction,
		host,
		app,
		prof.Args["resolution"], fmt.Sprintf("%dx%d", width, height),
		prof.Args["fps"], strconv.Itoa(fps),
		prof.Args["bitrate_kbps"], strconv.FormatInt(bitrateKbps, 10),
		prof.Args["display_mode"], displayMode,
	}
	if codec != "" && prof.Args["video_codec"] != "" {
		args = append(args, prof.Args["video_codec"], codec)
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
