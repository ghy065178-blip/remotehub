package rustdesk

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"remotehub/pkg/model"
)

var validPeerIDRe = regexp.MustCompile(`^[0-9A-Za-z_-]{1,64}$`)

func ValidatePeerID(peerID string) error {
	if !validPeerIDRe.MatchString(peerID) {
		return fmt.Errorf("invalid rustdesk peer_id %q", peerID)
	}
	return nil
}

func Locate(overridePath string) (string, bool) {
	if overridePath != "" {
		if st, err := os.Stat(overridePath); err == nil && !st.IsDir() {
			return overridePath, true
		}
		return "", false
	}
	prof, err := LoadProfile()
	if err != nil {
		return "", false
	}
	var candidates []string
	if c := prof.DefaultPaths[runtime.GOOS]; c != "" {
		candidates = append(candidates, c)
	}
	if runtime.GOOS == "windows" {
		candidates = append(candidates,
			`C:\Program Files (x86)\RustDesk\rustdesk.exe`,
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "RustDesk", "rustdesk.exe"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "RustDesk", "rustdesk.exe"),
			"rustdesk.exe",
		)
	}
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		if !strings.ContainsAny(candidate, `/\`) {
			if resolved, err := exec.LookPath(candidate); err == nil {
				return resolved, true
			}
			continue
		}
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate, true
		}
	}
	return "", false
}

func DefaultTOMLPath() string {
	prof, err := LoadProfile()
	if err != nil {
		return ""
	}
	rel := prof.ConfigPaths[runtime.GOOS]
	if rel == "" {
		return ""
	}
	switch runtime.GOOS {
	case "windows":
		appData := os.Getenv("APPDATA")
		if appData == "" {
			return ""
		}
		return filepath.Join(appData, rel)
	default:
		home, _ := os.UserHomeDir()
		if home == "" {
			return ""
		}
		return filepath.Join(home, rel)
	}
}

func ParsePeerIDFromTOML(raw string) (string, bool) {
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "id") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) != 2 || strings.TrimSpace(parts[0]) != "id" {
				continue
			}
			val := strings.TrimSpace(parts[1])
			val = strings.Trim(val, `"'`)
			if validPeerIDRe.MatchString(val) {
				return val, true
			}
		}
	}
	return "", false
}

type HostAdapter struct {
	BinaryOverride string
	ConfigOverride string
	ExtraEnv       []string
	IsProcessAlive func() bool
}

func (h *HostAdapter) GetPeerID(ctx context.Context) (string, error) {
	bin, ok := Locate(h.BinaryOverride)
	if ok {
		prof, _ := LoadProfile()
		flag := prof.Flags["get_id"]
		if flag == "" {
			flag = "--get-id"
		}
		cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(cctx, bin, flag)
		if len(h.ExtraEnv) > 0 {
			cmd.Env = append(os.Environ(), h.ExtraEnv...)
		}
		if out, err := cmd.Output(); err == nil {
			lines := strings.Fields(string(out))
			if len(lines) > 0 && validPeerIDRe.MatchString(lines[len(lines)-1]) {
				return lines[len(lines)-1], nil
			}
		}
	}

	cfgPath := h.ConfigOverride
	if cfgPath == "" {
		cfgPath = DefaultTOMLPath()
	}
	if cfgPath != "" {
		if raw, err := os.ReadFile(cfgPath); err == nil {
			if id, found := ParsePeerIDFromTOML(string(raw)); found {
				return id, nil
			}
		}
	}
	return "", errors.New("rustdesk peer_id unavailable")
}

func (h *HostAdapter) Status(ctx context.Context) model.RustDeskStatus {
	bin, ok := Locate(h.BinaryOverride)
	if !ok {
		return model.RustDeskStatus{
			Installed: model.TriNo,
			Online:    false,
		}
	}
	st := model.RustDeskStatus{
		Installed: model.TriYes,
	}
	if id, err := h.GetPeerID(ctx); err == nil {
		st.PeerID = id
	}
	if h.IsProcessAlive != nil {
		st.Online = h.IsProcessAlive() && st.PeerID != ""
	} else {
		// If binary exists and peer ID resolved, report online when process is detected or binary responded.
		_ = bin
		st.Online = st.PeerID != "" && defaultProcessRunning()
	}
	return st
}

func defaultProcessRunning() bool {
	var name string
	switch runtime.GOOS {
	case "darwin":
		name = "RustDesk"
	case "windows":
		name = "rustdesk.exe"
	default:
		name = "rustdesk"
	}
	if runtime.GOOS == "windows" {
		out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq "+name, "/FO", "CSV", "/NH").Output()
		return err == nil && strings.Contains(strings.ToLower(string(out)), strings.ToLower(name))
	}
	err := exec.Command("pgrep", "-x", name).Run()
	return err == nil
}

func (h *HostAdapter) ApplyServerConfig(ctx context.Context, idServer, relayServer, key string) error {
	bin, ok := Locate(h.BinaryOverride)
	if !ok {
		return errors.New(model.ErrUpstreamNotInstalled)
	}
	prof, err := LoadProfile()
	if err != nil {
		return err
	}
	optFlag := prof.Flags["option"]
	if optFlag == "" {
		optFlag = "--option"
	}

	pairs := []struct {
		opt string
		val string
	}{
		{prof.Options["rendezvous_server"], idServer},
		{prof.Options["relay_server"], relayServer},
		{prof.Options["key"], key},
	}
	for _, p := range pairs {
		if p.val == "" {
			continue
		}
		cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		cmd := exec.CommandContext(cctx, bin, optFlag, p.opt, p.val)
		if len(h.ExtraEnv) > 0 {
			cmd.Env = append(os.Environ(), h.ExtraEnv...)
		}
		out, err := cmd.CombinedOutput()
		cancel()
		outStr := string(out)
		if err != nil || strings.Contains(strings.ToLower(outStr), "administrative privileges required") {
			return fmt.Errorf("apply rustdesk option %s failed: %v (%s)", p.opt, err, strings.TrimSpace(outStr))
		}
	}
	return nil
}
