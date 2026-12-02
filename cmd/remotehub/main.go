package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"remotehub/control-plane/api"
	"remotehub/control-plane/audit"
	"remotehub/control-plane/auth"
	"remotehub/control-plane/device-registry"
	"remotehub/control-plane/session-broker"
	"remotehub/desktop-shell"
	"remotehub/host-agent/capability-probe"
	"remotehub/pkg/bootstrap"
	"remotehub/pkg/hubclient"
	"remotehub/pkg/model"
	"remotehub/pkg/netdiag"
)

func main() {
	// Native macOS .app / Windows double-click launch (no subcommand or Finder -psn_* flag).
	if len(os.Args) < 2 || strings.HasPrefix(os.Args[1], "-psn_") {
		runDesktopApp()
		return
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
	case "setup":
		runSetup(os.Args[2:])
	case "launch":
		runLaunch(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: remotehub [login|devices|connect|ui|setup|launch] [flags]")
}

func openBrowser(targetURL string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", targetURL)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL)
	default:
		cmd = exec.Command("xdg-open", targetURL)
	}
	_ = cmd.Start()
}

func isUIAlreadyRunning(uiListen string) bool {
	client := &http.Client{Timeout: 500 * time.Millisecond}
	resp, err := client.Get("http://" + uiListen + "/api/shell/info")
	if err != nil {
		return false
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func setupDesktopLogFile() {
	var logDir string
	switch runtime.GOOS {
	case "darwin":
		home, _ := os.UserHomeDir()
		logDir = filepath.Join(home, "Library", "Logs", "RemoteHub")
	case "windows":
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base, _ = os.UserHomeDir()
		}
		logDir = filepath.Join(base, "RemoteHub", "Logs")
	default:
		home, _ := os.UserHomeDir()
		logDir = filepath.Join(home, ".remotehub", "logs")
	}
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(logDir, "ui.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err == nil {
		log.SetOutput(io.MultiWriter(os.Stderr, f))
	}
}

func runDesktopApp() {
	setupDesktopLogFile()
	uiListen := "127.0.0.1:47900"
	if isUIAlreadyRunning(uiListen) {
		log.Printf("RemoteHub UI already listening on %s, opening browser", uiListen)
		openBrowser("http://" + uiListen)
		return
	}

	cfgPath := shell.DefaultControllerConfigPath()
	cfg, err := shell.LoadControllerConfig(cfgPath)
	useEmbeddedHub := err != nil || cfg.HubURL == "" || strings.Contains(cfg.HubURL, "127.0.0.1:8780") || strings.Contains(cfg.HubURL, "localhost:8780")

	args := []string{"-ui-listen", uiListen, "-open-browser"}
	if useEmbeddedHub {
		args = append(args, "-with-hub", "-hub-listen", "0.0.0.0:8780")
	}
	runLaunch(args)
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
		log.Fatal("usage: remotehub connect <device_id> [--mode support|high_fps] [--preset 1080p144|1080p240|1440p165|4k120] [--fps N] [--bitrate-mbps M] [--codec HEVC|AV1] [--yuv444] [--hdr] [--overlay]")
	}
	deviceID := args[0]
	fs := flag.NewFlagSet("connect", flag.ExitOnError)
	cfgPath := fs.String("config", shell.DefaultControllerConfigPath(), "controller config path")
	mode := fs.String("mode", model.ModeSupport, "session mode: support or high_fps")
	preset := fs.String("preset", "1080p144", "high_fps preset")
	customRes := fs.String("resolution", "", "custom resolution e.g. 2560x1440")
	customFPS := fs.Int("fps", 0, "custom FPS (10-480)")
	customMbps := fs.Int64("bitrate-mbps", 0, "custom bitrate in Mbps (e.g. 30, 50)")
	codecFlag := fs.String("codec", "", "video codec: auto, H.264, HEVC, AV1")
	yuv444 := fs.Bool("yuv444", false, "enable YUV 4:4:4 sampling for crisp text")
	hdr := fs.Bool("hdr", false, "enable HDR streaming")
	overlay := fs.Bool("overlay", false, "show performance overlay")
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
	res, fps, bps, codec, yuv := shell.ResolvePresetFull(*preset)
	if *customRes != "" {
		res = *customRes
	}
	if *customFPS > 0 {
		fps = *customFPS
	}
	if *customMbps > 0 {
		bps = *customMbps * 1000000
	}
	if *codecFlag != "" {
		codec = *codecFlag
	}
	if *yuv444 {
		yuv = true
	}

	addrs := cfg.ControllerAddresses
	if len(addrs) == 0 {
		addrs = probe.Probe(context.Background(), probe.Options{}).Network.Addresses
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	sess, err := runner.ConnectAndWait(ctx, shell.ConnectRequest{
		DeviceID:            deviceID,
		Mode:                *mode,
		RequestedResolution: res,
		RequestedFPS:        fps,
		RequestedBitrateBPS: bps,
		RequestedCodec:      codec,
		RequestedYUV444:     yuv,
		RequestedHDR:        *hdr,
		PerformanceOverlay:  *overlay,
		ControllerAddresses: addrs,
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
	openFlag := fs.Bool("open-browser", false, "open browser once UI listener is ready")
	_ = fs.Parse(args)

	cfg, err := shell.LoadControllerConfig(*cfgPath)
	if err != nil {
		cfg = shell.ControllerConfig{
			HubURL:   "http://127.0.0.1:8780",
			StateDir: filepath.Join(filepath.Dir(*cfgPath), "sessions"),
		}
	}
	serveLocalUI(cfg, *listen, *openFlag)
}

func runSetup(args []string) {
	fs := flag.NewFlagSet("setup", flag.ExitOnError)
	role := fs.String("role", "both", "installation role: both, host, or controller")
	withTailscale := fs.Bool("tailscale", true, "include Tailscale for zero-server cross-network P2P")
	apply := fs.Bool("apply", false, "execute installation of missing components via system package manager")
	_ = fs.Parse(args)

	envRep := bootstrap.Inspect(bootstrap.InspectOptions{})
	netRep := netdiag.Diagnose(context.Background(), nil)

	out := map[string]any{
		"environment": envRep,
		"network":     netRep,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(out)

	if !*apply {
		return
	}
	steps, err := bootstrap.BuildInstallPlan(runtime.GOOS, *role, *withTailscale)
	if err != nil {
		log.Fatalf("build install plan: %v", err)
	}
	installed := make(map[string]bool)
	for _, c := range envRep.Components {
		installed[c.Name] = c.Installed
	}
	for _, st := range steps {
		if installed[st.Component] {
			fmt.Printf("[skip] %s 已安装\n", st.Component)
			continue
		}
		fmt.Printf("[install] %s ...\n", st.Label)
		cmdOut, err := bootstrap.ExecuteStep(context.Background(), st)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[fail] %s: %v\n%s\n", st.Component, err, cmdOut)
		} else {
			fmt.Printf("[ok] %s 安装完成\n", st.Component)
		}
	}
}

func runLaunch(args []string) {
	fs := flag.NewFlagSet("launch", flag.ExitOnError)
	cfgPath := fs.String("config", shell.DefaultControllerConfigPath(), "controller config path")
	withHub := fs.Bool("with-hub", false, "also run embedded Hub API in the same process")
	hubData := fs.String("hub-data", filepath.Join(filepath.Dir(shell.DefaultControllerConfigPath()), "hub-data"), "embedded Hub data dir")
	hubListen := fs.String("hub-listen", "0.0.0.0:8780", "embedded Hub listen address")
	uiListen := fs.String("ui-listen", "127.0.0.1:47900", "local UI listen address")
	openFlag := fs.Bool("open-browser", false, "open browser automatically after listener is bound")
	_ = fs.Parse(args)

	if *openFlag && isUIAlreadyRunning(*uiListen) {
		openBrowser("http://" + *uiListen)
		return
	}

	cfg, err := shell.LoadControllerConfig(*cfgPath)
	if err != nil {
		cfg = shell.ControllerConfig{
			HubURL:   "http://127.0.0.1:8780",
			StateDir: filepath.Join(filepath.Dir(*cfgPath), "sessions"),
		}
	}

	if *withHub {
		sec, err := auth.LoadOrCreateSecret(filepath.Join(*hubData, "hub.secret"))
		if err != nil {
			log.Fatalf("init embedded hub secret: %v", err)
		}
		tm := auth.NewTokenManager(sec, nil)
		us, err := auth.NewUserStore(filepath.Join(*hubData, "users.json"))
		if err != nil {
			log.Fatalf("init embedded hub users: %v", err)
		}
		if cfg.Token == "" {
			tok, err := us.AddUser("local-admin", auth.RoleOperator)
			if err != nil {
				log.Fatalf("create local operator: %v", err)
			}
			cfg.HubURL = "http://127.0.0.1:8780"
			cfg.Token = tok
			_ = shell.SaveControllerConfig(*cfgPath, cfg)
			log.Printf("initialized local Hub operator token in %s (0600)", *cfgPath)
		}
		es, _ := auth.NewEnrollmentStore(filepath.Join(*hubData, "enroll.json"), nil)
		reg, err := registry.New(registry.NewFileStore(filepath.Join(*hubData, "devices.json")), nil, 30*time.Second)
		if err != nil {
			log.Fatalf("embedded registry: %v", err)
		}
		aud := audit.NewLogger(filepath.Join(*hubData, "audit.jsonl"), nil)
		brk, err := broker.New(broker.Options{
			StorePath: filepath.Join(*hubData, "sessions.json"),
			Registry:  reg,
			Tokens:    tm,
			Audit:     aud,
		})
		if err != nil {
			log.Fatalf("embedded broker: %v", err)
		}
		srv := api.NewServer(api.Config{
			Registry:   reg,
			Broker:     brk,
			Tokens:     tm,
			Users:      us,
			Enrollment: es,
			Audit:      aud,
		})
		go func() {
			ticker := time.NewTicker(5 * time.Second)
			defer ticker.Stop()
			for range ticker.C {
				brk.Sweep()
			}
		}()
		if hubLn, listenErr := net.Listen("tcp", *hubListen); listenErr != nil {
			log.Printf("embedded hub-api port %s already in use or unavailable (%v); continuing with existing Hub", *hubListen, listenErr)
		} else {
			go func() {
				log.Printf("embedded hub-api listening on %s", *hubListen)
				if err := http.Serve(hubLn, srv); err != nil && err != http.ErrServerClosed {
					log.Printf("embedded hub-api stopped: %v", err)
				}
			}()
		}
	}

	serveLocalUI(cfg, *uiListen, *openFlag)
}

func serveLocalUI(cfg shell.ControllerConfig, listen string, openOnReady bool) {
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

	ln, err := net.Listen("tcp", listen)
	if err != nil {
		if openOnReady && isUIAlreadyRunning(listen) {
			openBrowser("http://" + listen)
			return
		}
		log.Fatalf("failed to bind UI listener %s: %v", listen, err)
	}

	srv := &http.Server{
		Handler: shell.UIHandler(cfg, runner),
	}
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(c)
	}()

	log.Printf("remotehub ui listening on http://%s", listen)
	if openOnReady {
		openBrowser("http://" + listen)
	}
	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
