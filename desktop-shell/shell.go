package shell

import (
	"encoding/json"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"remotehub/console"
	"remotehub/host-agent/moonlight-adapter"
	"remotehub/pkg/hubclient"
	"remotehub/pkg/model"
)

type ControllerConfig struct {
	HubURL              string          `json:"hub_url"`
	Token               string          `json:"token"`
	ControllerDeviceID  string          `json:"controller_device_id,omitempty"`
	ControllerName      string          `json:"controller_name,omitempty"`
	RustDeskPath        string          `json:"rustdesk_path,omitempty"`
	MoonlightPath       string          `json:"moonlight_path,omitempty"`
	RustDeskRequestAppr bool            `json:"rustdesk_request_approval,omitempty"`
	ForbiddenHosts      []string        `json:"forbidden_hosts,omitempty"`
	ControllerAddresses []model.Address `json:"controller_addresses,omitempty"`
	StateDir            string          `json:"state_dir,omitempty"`
}

func DefaultControllerConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".remotehub", "controller.json")
}

func LoadControllerConfig(path string) (ControllerConfig, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ControllerConfig{}, err
	}
	var cfg ControllerConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return ControllerConfig{}, err
	}
	if cfg.StateDir == "" {
		cfg.StateDir = filepath.Join(filepath.Dir(path), "sessions")
	}
	if cfg.ControllerName == "" {
		if hn, err := os.Hostname(); err == nil && hn != "" {
			cfg.ControllerName = hn
		} else {
			cfg.ControllerName = "desktop"
		}
	}
	if cfg.ControllerDeviceID == "" {
		cfg.ControllerDeviceID = "ctrl-" + cfg.ControllerName
	}
	return cfg, nil
}

func SaveControllerConfig(path string, cfg ControllerConfig) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "ctrl-cfg-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	_ = tmp.Chmod(0o600)
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, path)
}

func ResolvePreset(preset string) (res string, fps int, bitrate int64) {
	if p, ok := moonlight.Presets[preset]; ok {
		return "1920x1080", p.FPS, p.BitrateKbps * 1000
	}
	return "1920x1080", 60, 12000000
}

func UIHandler(cfg ControllerConfig, runner *Runner) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/shell/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"mode":    "shell",
			"hub_url": cfg.HubURL,
		})
	})

	mux.HandleFunc("POST /api/shell/connect", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			DeviceID string `json:"device_id"`
			Mode     string `json:"mode"`
			Preset   string `json:"preset"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(model.APIError{Error: model.ErrInvalidRequest, Detail: err.Error()})
			return
		}
		res, fps, bps := ResolvePreset(req.Preset)
		sess, err := runner.StartAsync(r.Context(), ConnectRequest{
			DeviceID:            req.DeviceID,
			Mode:                req.Mode,
			RequestedResolution: res,
			RequestedFPS:        fps,
			RequestedBitrateBPS: bps,
			Permissions:         model.Permissions{View: true, Input: true},
		})
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(model.APIError{Error: "connect_failed", Detail: err.Error()})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(sess)
	})

	if target, err := url.Parse(cfg.HubURL); err == nil && cfg.HubURL != "" {
		proxy := httputil.NewSingleHostReverseProxy(target)
		origDirector := proxy.Director
		proxy.Director = func(req *http.Request) {
			origDirector(req)
			if cfg.Token != "" {
				req.Header.Set("Authorization", "Bearer "+cfg.Token)
			}
		}
		if runner.Hub != nil && runner.Hub.HTTPClient != nil && runner.Hub.HTTPClient.Transport != nil {
			proxy.Transport = runner.Hub.HTTPClient.Transport
		}
		mux.Handle("/v1/", proxy)
	}

	mux.Handle("/", console.Handler())
	return mux
}

var _ = strings.TrimSpace
var _ = hubclient.New
