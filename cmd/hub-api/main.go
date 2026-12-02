package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"remotehub/control-plane/api"
	"remotehub/control-plane/audit"
	"remotehub/control-plane/auth"
	"remotehub/control-plane/device-registry"
	"remotehub/control-plane/session-broker"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "init":
		runInit(os.Args[2:])
	case "user":
		runUser(os.Args[2:])
	case "enroll-code":
		runEnrollCode(os.Args[2:])
	case "serve":
		runServe(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: hub-api <init|user add|enroll-code|serve> [flags]")
}

func runInit(args []string) {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	dataDir := fs.String("data", "./data/hub", "hub data directory")
	_ = fs.Parse(args)

	secPath := filepath.Join(*dataDir, "hub.secret")
	if _, err := auth.LoadOrCreateSecret(secPath); err != nil {
		log.Fatalf("init secret: %v", err)
	}
	if _, err := auth.NewUserStore(filepath.Join(*dataDir, "users.json")); err != nil {
		log.Fatalf("init users: %v", err)
	}
	if _, err := auth.NewEnrollmentStore(filepath.Join(*dataDir, "enroll.json"), nil); err != nil {
		log.Fatalf("init enroll: %v", err)
	}
	fmt.Printf("initialized hub data dir %s (secret mode 0600)\n", *dataDir)
}

func runUser(args []string) {
	if len(args) < 2 || args[0] != "add" {
		fmt.Fprintln(os.Stderr, "usage: hub-api user add <username> [-data DIR]")
		os.Exit(2)
	}
	username := args[1]
	fs := flag.NewFlagSet("user add", flag.ExitOnError)
	dataDir := fs.String("data", "./data/hub", "hub data directory")
	_ = fs.Parse(args[2:])

	us, err := auth.NewUserStore(filepath.Join(*dataDir, "users.json"))
	if err != nil {
		log.Fatalf("open users: %v", err)
	}
	tok, err := us.AddUser(username, auth.RoleOperator)
	if err != nil {
		log.Fatalf("add user: %v", err)
	}
	fmt.Printf("created operator %s\ntoken (shown once): %s\n", username, tok)
}

func runEnrollCode(args []string) {
	fs := flag.NewFlagSet("enroll-code", flag.ExitOnError)
	dataDir := fs.String("data", "./data/hub", "hub data directory")
	by := fs.String("by", "cli", "creator name")
	_ = fs.Parse(args)

	es, err := auth.NewEnrollmentStore(filepath.Join(*dataDir, "enroll.json"), nil)
	if err != nil {
		log.Fatalf("open enroll store: %v", err)
	}
	ec, err := es.Create(*by, 10*time.Minute)
	if err != nil {
		log.Fatalf("create code: %v", err)
	}
	fmt.Printf("enrollment code: %s (expires %s)\n", ec.Code, ec.ExpiresAt.Format(time.RFC3339))
}

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	listen := fs.String("listen", "127.0.0.1:8780", "listen address")
	dataDir := fs.String("data", "./data/hub", "hub data directory")
	tlsCert := fs.String("tls-cert", "", "TLS certificate path")
	tlsKey := fs.String("tls-key", "", "TLS private key path")
	hbbrHosts := fs.String("hbbr-hosts", "", "comma-separated forbidden hbbr host IPs")
	_ = fs.Parse(args)

	sec, err := auth.LoadOrCreateSecret(filepath.Join(*dataDir, "hub.secret"))
	if err != nil {
		log.Fatalf("load secret: %v", err)
	}
	tm := auth.NewTokenManager(sec, nil)
	us, err := auth.NewUserStore(filepath.Join(*dataDir, "users.json"))
	if err != nil {
		log.Fatalf("users: %v", err)
	}
	es, err := auth.NewEnrollmentStore(filepath.Join(*dataDir, "enroll.json"), nil)
	if err != nil {
		log.Fatalf("enroll store: %v", err)
	}
	devStore := registry.NewFileStore(filepath.Join(*dataDir, "devices.json"))
	reg, err := registry.New(devStore, nil, 30*time.Second)
	if err != nil {
		log.Fatalf("registry: %v", err)
	}
	aud := audit.NewLogger(filepath.Join(*dataDir, "audit.jsonl"), nil)

	var forbidden []string
	for _, h := range strings.Split(*hbbrHosts, ",") {
		if trimmed := strings.TrimSpace(h); trimmed != "" {
			forbidden = append(forbidden, trimmed)
		}
	}
	brk, err := broker.New(broker.Options{
		StorePath:      filepath.Join(*dataDir, "sessions.json"),
		Registry:       reg,
		Tokens:         tm,
		Audit:          aud,
		ForbiddenHosts: forbidden,
	})
	if err != nil {
		log.Fatalf("broker: %v", err)
	}

	srv := api.NewServer(api.Config{
		Registry:   reg,
		Broker:     brk,
		Tokens:     tm,
		Users:      us,
		Enrollment: es,
		Audit:      aud,
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				brk.Sweep()
			}
		}
	}()

	httpSrv := &http.Server{
		Addr:    *listen,
		Handler: srv,
	}
	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutCtx)
	}()

	log.Printf("hub-api listening on %s", *listen)
	if *tlsCert != "" && *tlsKey != "" {
		if err := httpSrv.ListenAndServeTLS(*tlsCert, *tlsKey); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
		return
	}
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
