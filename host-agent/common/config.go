package common

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type SunshineAPIConfig struct {
	User         string `json:"user"`
	PasswordFile string `json:"password_file"`
	BaseURL      string `json:"base_url,omitempty"`
	NVHTTPURL    string `json:"nvhttp_url,omitempty"`
}

type RustDeskServerConfig struct {
	IDServer    string `json:"id_server"`
	RelayServer string `json:"relay_server"`
	Key         string `json:"key"`
}

type Config struct {
	HubURL             string               `json:"hub_url"`
	DeviceID           string               `json:"device_id"`
	DeviceName         string               `json:"device_name,omitempty"`
	DeviceToken        string               `json:"device_token"`
	CapabilitySecret   string               `json:"capability_secret,omitempty"`
	StateDir           string               `json:"state_dir,omitempty"`
	RustDeskPath       string               `json:"rustdesk_path,omitempty"`
	SunshinePath       string               `json:"sunshine_path,omitempty"`
	SunshineAPI        SunshineAPIConfig    `json:"sunshine_api"`
	ManageProcesses    bool                 `json:"manage_processes"`
	RustDeskServer     RustDeskServerConfig `json:"rustdesk_server"`
	HBBRHosts          []string             `json:"hbbr_hosts,omitempty"`
	LANSubnets         []string             `json:"lan_subnets,omitempty"`
	WGCIDRs            []string             `json:"wg_cidrs,omitempty"`
	LocalIPCListenAddr string               `json:"local_ipc_listen_addr,omitempty"`
}

func DefaultConfigPath() string {
	switch runtime.GOOS {
	case "darwin":
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "Library", "Application Support", "RemoteHub", "agent.json")
	case "windows":
		pd := os.Getenv("ProgramData")
		if pd == "" {
			pd = `C:\ProgramData`
		}
		return filepath.Join(pd, "RemoteHub", "agent.json")
	default:
		home, _ := os.UserHomeDir()
		return filepath.Join(home, ".config", "remotehub", "agent.json")
	}
}

func LoadConfig(path string) (Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return Config{}, err
	}
	if cfg.StateDir == "" {
		cfg.StateDir = filepath.Join(filepath.Dir(path), "state")
	}
	if cfg.LocalIPCListenAddr == "" {
		cfg.LocalIPCListenAddr = "127.0.0.1:47801"
	}
	return cfg, nil
}

func SaveConfig(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "agent-cfg-*.tmp")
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

func ReadPasswordFile(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(raw), "\r\n"), nil
}
