package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"remotehub/host-agent/common"
	"remotehub/host-agent/moonlight-adapter"
	"remotehub/host-agent/rustdesk-adapter"
	"remotehub/pkg/hubclient"
	"remotehub/pkg/model"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "enroll":
		runEnroll(os.Args[2:])
	case "probe":
		runProbe(os.Args[2:])
	case "status":
		runStatus(os.Args[2:])
	case "configure-rustdesk":
		runConfigureRustDesk(os.Args[2:])
	case "run":
		runAgent(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: remotehub-agent <enroll|probe|status|configure-rustdesk|run> [flags]")
}

func loadCfgOrDefault(cfgPath string) common.Config {
	cfg, err := common.LoadConfig(cfgPath)
	if err != nil {
		hn, _ := os.Hostname()
		if hn == "" {
			hn = "local-host"
		}
		return common.Config{
			DeviceID:   "hub-dev-" + hn,
			DeviceName: hn,
			StateDir:   filepath.Join(filepath.Dir(cfgPath), "state"),
		}
	}
	return cfg
}

func runEnroll(args []string) {
	fs := flag.NewFlagSet("enroll", flag.ExitOnError)
	cfgPath := fs.String("config", common.DefaultConfigPath(), "agent config path")
	hubURL := fs.String("hub", "", "Hub API base URL")
	code := fs.String("code", "", "enrollment code")
	deviceID := fs.String("device-id", "", "optional device ID")
	deviceName := fs.String("name", "", "device display name")
	_ = fs.Parse(args)

	if *hubURL == "" || *code == "" {
		log.Fatal("-hub and -code are required")
	}
	if *deviceName == "" {
		*deviceName, _ = os.Hostname()
	}
	plat := runtime.GOOS
	if plat == "darwin" {
		plat = "macos"
	}

	hc := hubclient.New(*hubURL, "", nil)
	resp, err := hc.Enroll(context.Background(), hubclient.EnrollRequest{
		Code:     *code,
		DeviceID: *deviceID,
		Name:     *deviceName,
		Platform: plat,
	})
	if err != nil {
		log.Fatalf("enroll failed: %v", err)
	}

	cfg := loadCfgOrDefault(*cfgPath)
	cfg.HubURL = *hubURL
	cfg.DeviceID = resp.DeviceID
	cfg.DeviceName = *deviceName
	cfg.DeviceToken = resp.DeviceToken
	if err := common.SaveConfig(*cfgPath, cfg); err != nil {
		log.Fatalf("save config: %v", err)
	}
	fmt.Printf("enrolled device_id=%s config=%s\n", resp.DeviceID, *cfgPath)
}

func runProbe(args []string) {
	fs := flag.NewFlagSet("probe", flag.ExitOnError)
	cfgPath := fs.String("config", common.DefaultConfigPath(), "agent config path")
	_ = fs.Parse(args)

	cfg := loadCfgOrDefault(*cfgPath)
	ag := common.NewAgent(cfg, nil, nil, nil)
	rec := ag.ProbeDevice(context.Background())
	rec.Modes = model.EvaluateModes(rec, nil)

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rec); err != nil {
		log.Fatal(err)
	}
}

func runStatus(args []string) {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	cfgPath := fs.String("config", common.DefaultConfigPath(), "agent config path")
	_ = fs.Parse(args)

	cfg := loadCfgOrDefault(*cfgPath)
	rd := &rustdesk.HostAdapter{BinaryOverride: cfg.RustDeskPath}
	sc := &moonlight.SunshineClient{BinaryOverride: cfg.SunshinePath}
	out := map[string]any{
		"device_id": cfg.DeviceID,
		"rustdesk":  rd.Status(context.Background()),
		"sunshine":  sc.Status(context.Background()),
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(out)
}

func runConfigureRustDesk(args []string) {
	fs := flag.NewFlagSet("configure-rustdesk", flag.ExitOnError)
	cfgPath := fs.String("config", common.DefaultConfigPath(), "agent config path")
	_ = fs.Parse(args)

	cfg, err := common.LoadConfig(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	rd := &rustdesk.HostAdapter{BinaryOverride: cfg.RustDeskPath}
	if err := rd.ApplyServerConfig(context.Background(), cfg.RustDeskServer.IDServer, cfg.RustDeskServer.RelayServer, cfg.RustDeskServer.Key); err != nil {
		log.Fatal(err)
	}
	fmt.Println("rustdesk server options configured")
}

func runAgent(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	cfgPath := fs.String("config", common.DefaultConfigPath(), "agent config path")
	_ = fs.Parse(args)

	cfg, err := common.LoadConfig(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	lm, err := common.NewLeaseManager(filepath.Join(cfg.StateDir, "leases.json"), nil)
	if err != nil {
		log.Fatalf("lease manager: %v", err)
	}
	var confirmer common.Confirmer
	if os.Getenv("REMOTEHUB_DEV") == "1" {
		confirmer, _ = common.NewAutoApproveConfirmer()
	} else {
		confirmer = common.NewOSConfirmer()
	}
	hc := hubclient.New(cfg.HubURL, cfg.DeviceToken, nil)
	ag := common.NewAgent(cfg, hc, lm, confirmer)

	ipcTok, err := common.LoadOrCreateIPCToken(filepath.Join(cfg.StateDir, "ipc.token"))
	if err == nil {
		ipcHandler := common.NewIPCHandler(ipcTok, func() map[string]any {
			return map[string]any{
				"device_id": cfg.DeviceID,
				"leases":    lm.ActiveLeases(),
			}
		}, func(sessionID string) error {
			return ag.LocalRevokeSession(context.Background(), sessionID)
		})
		ipcSrv := &http.Server{
			Addr:    cfg.LocalIPCListenAddr,
			Handler: ipcHandler,
		}
		go func() {
			if err := ipcSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Printf("local IPC listener error: %v", err)
			}
		}()
		defer func() {
			c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = ipcSrv.Shutdown(c)
		}()
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := ag.Run(ctx); err != nil && ctx.Err() == nil {
		log.Fatalf("agent exited with error: %v", err)
	}
}
