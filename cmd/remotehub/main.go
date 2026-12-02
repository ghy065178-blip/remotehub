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
	"syscall"
	"time"

	"remotehub/desktop-shell"
	"remotehub/pkg/hubclient"
	"remotehub/pkg/model"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "login":
		runLogin(os.Args[2:])
	case "devices":
		runDevices(os.Args[2:])
	case "connect":
		runConnect(os.Args[2:])
	case "ui":
		runUI(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: remotehub <login|devices|connect|ui> [flags]")
}

func runLogin(args []string) {
	fs := flag.NewFlagSet("login", flag.ExitOnError)
	cfgPath := fs.String("config", shell.DefaultControllerConfigPath(), "controller config path")
	hubURL := fs.String("hub", "", "Hub API base URL")
	token := fs.String("token", "", "operator token")
	_ = fs.Parse(args)

	if *hubURL == "" || *token == "" {
		log.Fatal("-hub and -token are required")
	}
	cfg, _ := shell.LoadControllerConfig(*cfgPath)
	cfg.HubURL = *hubURL
	cfg.Token = *token
	if err := shell.SaveControllerConfig(*cfgPath, cfg); err != nil {
		log.Fatalf("save controller config: %v", err)
	}
	fmt.Printf("saved login config to %s\n", *cfgPath)
}

func runDevices(args []string) {
	fs := flag.NewFlagSet("devices", flag.ExitOnError)
	cfgPath := fs.String("config", shell.DefaultControllerConfigPath(), "controller config path")
	_ = fs.Parse(args)

	cfg, err := shell.LoadControllerConfig(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	hc := hubclient.New(cfg.HubURL, cfg.Token, nil)
	devs, err := hc.ListDevices(context.Background())
	if err != nil {
		log.Fatalf("list devices: %v", err)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(devs)
}

func runConnect(args []string) {
	if len(args) == 0 {
		log.Fatal("usage: remotehub connect <device_id> [--mode support|high_fps] [--preset 1080p60|1080p120|1080p144]")
	}
	deviceID := args[0]
	fs := flag.NewFlagSet("connect", flag.ExitOnError)
	cfgPath := fs.String("config", shell.DefaultControllerConfigPath(), "controller config path")
	mode := fs.String("mode", model.ModeSupport, "session mode: support or high_fps")
	preset := fs.String("preset", "1080p60", "high_fps preset")
	_ = fs.Parse(args[1:])

	cfg, err := shell.LoadControllerConfig(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	hc := hubclient.New(cfg.HubURL, cfg.Token, nil)
	launcher := &shell.Launcher{
		RustDeskPath:            cfg.RustDeskPath,
		MoonlightPath:           cfg.MoonlightPath,
		RustDeskRequestApproval: cfg.RustDeskRequestAppr,
		ForbiddenHosts:          cfg.ForbiddenHosts,
	}
	runner := shell.NewRunner(cfg, hc, launcher)
	res, fps, bps := shell.ResolvePreset(*preset)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	sess, err := runner.ConnectAndWait(ctx, shell.ConnectRequest{
		DeviceID:            deviceID,
		Mode:                *mode,
		RequestedResolution: res,
		RequestedFPS:        fps,
		RequestedBitrateBPS: bps,
		Permissions:         model.Permissions{View: true, Input: true},
	})
	if err != nil {
		log.Fatalf("connect failed: %v", err)
	}
	fmt.Printf("session %s ended with state=%s\n", sess.SessionID, sess.State)
}

func runUI(args []string) {
	fs := flag.NewFlagSet("ui", flag.ExitOnError)
	cfgPath := fs.String("config", shell.DefaultControllerConfigPath(), "controller config path")
	listen := fs.String("listen", "127.0.0.1:47900", "local UI listen address")
	_ = fs.Parse(args)

	cfg, err := shell.LoadControllerConfig(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	hc := hubclient.New(cfg.HubURL, cfg.Token, nil)
	launcher := &shell.Launcher{
		RustDeskPath:            cfg.RustDeskPath,
		MoonlightPath:           cfg.MoonlightPath,
		RustDeskRequestApproval: cfg.RustDeskRequestAppr,
		ForbiddenHosts:          cfg.ForbiddenHosts,
	}
	runner := shell.NewRunner(cfg, hc, launcher)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	runner.ReattachExisting(ctx)

	srv := &http.Server{
		Addr:    *listen,
		Handler: shell.UIHandler(cfg, runner),
	}
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(c)
	}()
	log.Printf("remotehub ui listening on http://%s", *listen)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
