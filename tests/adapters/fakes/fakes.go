package fakes

import (
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// MaybeRunFakeBinary runs fake RustDesk or Moonlight CLI behavior when REMOTEHUB_FAKE_MODE is set.
// Call from TestMain before m.Run() in adapter and integration tests.
func MaybeRunFakeBinary() {
	mode := os.Getenv("REMOTEHUB_FAKE_MODE")
	if mode == "" {
		return
	}
	args := os.Args[1:]
	switch mode {
	case "rustdesk":
		runFakeRustDesk(args)
	case "moonlight":
		runFakeMoonlight(args)
	default:
		fmt.Fprintf(os.Stderr, "unknown fake mode: %s\n", mode)
		os.Exit(2)
	}
}

func runFakeRustDesk(args []string) {
	if len(args) > 0 && args[0] == "--get-id" {
		peerID := os.Getenv("FAKE_PEER_ID")
		if peerID == "" {
			peerID = "123456789"
		}
		fmt.Println(peerID)
		os.Exit(0)
	}
	if len(args) > 0 && args[0] == "--option" {
		fmt.Println("ok")
		os.Exit(0)
	}
	if len(args) >= 2 && args[0] == "--connect" {
		blockOrExit()
	}
	os.Exit(0)
}

func runFakeMoonlight(args []string) {
	if len(args) == 0 {
		os.Exit(0)
	}
	if os.Getenv("FAKE_LOG_ARGS_FILE") != "" {
		_ = os.WriteFile(os.Getenv("FAKE_LOG_ARGS_FILE"), []byte(strings.Join(args, " ")+"\n"), 0o600)
	}
	switch args[0] {
	case "pair":
		if os.Getenv("FAKE_PAIR_FAIL") == "1" {
			fmt.Fprintln(os.Stderr, "pair failed")
			os.Exit(1)
		}
		os.Exit(0)
	case "quit":
		os.Exit(0)
	case "stream":
		blockOrExit()
	default:
		os.Exit(0)
	}
}

func blockOrExit() {
	exitAfterMs, _ := strconv.Atoi(os.Getenv("FAKE_EXIT_AFTER_MS"))
	exitCode, _ := strconv.Atoi(os.Getenv("FAKE_EXIT_CODE"))
	if exitAfterMs > 0 {
		time.Sleep(time.Duration(exitAfterMs) * time.Millisecond)
		os.Exit(exitCode)
	}
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	<-sigCh
	os.Exit(0)
}
