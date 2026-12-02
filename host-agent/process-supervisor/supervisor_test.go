package supervisor

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if os.Getenv("GO_SUPERVISOR_HELPER") == "1" {
		mode := os.Getenv("HELPER_MODE")
		switch mode {
		case "crash":
			fmt.Println("token=secret_helper_tok starting crash test")
			os.Exit(42)
		case "sleep":
			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
			fmt.Println("helper sleeping")
			<-sigCh
			os.Exit(0)
		}
	}
	os.Exit(m.Run())
}

func TestSupervisorCrashRestartAndRedact(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("executable: %v", err)
	}
	dir := t.TempDir()
	sup := New(Spec{
		Name:     "helper-crash",
		Path:     exe,
		StateDir: dir,
		Env:      []string{"GO_SUPERVISOR_HELPER=1", "HELPER_MODE=crash"},
		Restart:  RestartPolicy{MaxRestarts: 2, Backoff: 20 * time.Millisecond},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := sup.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		st := sup.Status()
		if !st.Running && st.Restarts == 2 && st.LastExitCode != nil && *st.LastExitCode == 42 {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	st := sup.Status()
	if st.Restarts != 2 {
		t.Fatalf("expected 2 restarts, got %+v", st)
	}
	if st.LastExitCode == nil || *st.LastExitCode != 42 {
		t.Fatalf("expected exit code 42, got %+v", st.LastExitCode)
	}
	if len(st.LogTail) == 0 {
		t.Fatalf("expected log tail")
	}
	for _, line := range st.LogTail {
		if strings.Contains(line, "secret_helper_tok") {
			t.Fatalf("secret leaked in supervisor log: %s", line)
		}
	}
	_ = sup.Stop(time.Second)
}

func TestSupervisorAdoptsExistingProcessOnRestart(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("executable: %v", err)
	}
	dir := t.TempDir()
	spec := Spec{
		Name:        "helper-sleep",
		Path:        exe,
		ProcessName: filepath.Base(exe),
		StateDir:    dir,
		Env:         []string{"GO_SUPERVISOR_HELPER=1", "HELPER_MODE=sleep"},
	}

	sup1 := New(spec)
	ctx := context.Background()
	if err := sup1.Start(ctx); err != nil {
		t.Fatalf("start sup1: %v", err)
	}
	st1 := sup1.Status()
	if !st1.Running || st1.PID <= 0 {
		t.Fatalf("expected sup1 running, got %+v", st1)
	}

	// Simulate agent restart: new Supervisor reading same StateDir/pidfile
	sup2 := New(spec)
	if err := sup2.Start(ctx); err != nil {
		t.Fatalf("start sup2: %v", err)
	}
	st2 := sup2.Status()
	if !st2.Running || !st2.Adopted || st2.PID != st1.PID {
		t.Fatalf("expected sup2 to adopt PID %d, got %+v", st1.PID, st2)
	}

	if err := sup2.Stop(2 * time.Second); err != nil {
		t.Fatalf("stop sup2: %v", err)
	}
	if stAfter := sup2.Status(); stAfter.Running {
		t.Fatalf("expected stopped after Stop(), got %+v", stAfter)
	}
}
