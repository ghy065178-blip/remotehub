package supervisor

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"remotehub/pkg/redact"
)

const maxLogTailLines = 200

type RestartPolicy struct {
	MaxRestarts int
	Backoff     time.Duration
}

type Spec struct {
	Name        string
	Path        string
	Args        []string
	Env         []string
	StateDir    string
	ProcessName string
	Restart     RestartPolicy
}

type Status struct {
	Name         string   `json:"name"`
	Running      bool     `json:"running"`
	PID          int      `json:"pid"`
	Adopted      bool     `json:"adopted"`
	Restarts     int      `json:"restarts"`
	LastExitCode *int     `json:"last_exit_code,omitempty"`
	LastError    string   `json:"last_error,omitempty"`
	LogTail      []string `json:"log_tail,omitempty"`
}

type Supervisor struct {
	mu           sync.Mutex
	spec         Spec
	cmd          *exec.Cmd
	pid          int
	running      bool
	adopted      bool
	stopping     bool
	restarts     int
	lastExitCode *int
	lastError    string
	logTail      []string
	stopCh       chan struct{}
	doneCh       chan struct{}
}

func New(spec Spec) *Supervisor {
	return &Supervisor{
		spec: spec,
	}
}

func (s *Supervisor) pidFilePath() string {
	if s.spec.StateDir == "" {
		return ""
	}
	return filepath.Join(s.spec.StateDir, s.spec.Name+".pid")
}

func (s *Supervisor) appendLog(line string) {
	cleaned := redact.RedactLine(strings.TrimRight(line, "\r\n"))
	s.mu.Lock()
	defer s.mu.Unlock()
	s.logTail = append(s.logTail, cleaned)
	if len(s.logTail) > maxLogTailLines {
		s.logTail = s.logTail[len(s.logTail)-maxLogTailLines:]
	}
}

func (s *Supervisor) readPidFile() (int, bool) {
	p := s.pidFilePath()
	if p == "" {
		return 0, false
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return 0, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil || pid <= 0 {
		return 0, false
	}
	return pid, true
}

func (s *Supervisor) writePidFile(pid int) {
	p := s.pidFilePath()
	if p == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	_ = os.WriteFile(p, []byte(strconv.Itoa(pid)+"\n"), 0o600)
}

func (s *Supervisor) removePidFile() {
	p := s.pidFilePath()
	if p == "" {
		return
	}
	_ = os.Remove(p)
}

// Adopt checks pidfile and process name so an agent restart never duplicates an existing process.
func (s *Supervisor) Adopt() (int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running && s.pid > 0 && isPIDAlive(s.pid) {
		return s.pid, true
	}
	if pid, ok := s.readPidFile(); ok {
		if isPIDAlive(pid) && processMatches(pid, s.spec.Path, s.spec.ProcessName) {
			s.pid = pid
			s.running = true
			s.adopted = true
			return pid, true
		}
		s.removePidFile()
	}
	if s.spec.ProcessName != "" {
		if pid, ok := findProcessByName(s.spec.ProcessName); ok {
			s.pid = pid
			s.running = true
			s.adopted = true
			s.writePidFile(pid)
			return pid, true
		}
	}
	return 0, false
}

func (s *Supervisor) Start(ctx context.Context) error {
	if pid, ok := s.Adopt(); ok && pid > 0 {
		s.mu.Lock()
		if s.doneCh == nil {
			s.stopCh = make(chan struct{})
			s.doneCh = make(chan struct{})
			go s.watchAdopted(pid, s.stopCh, s.doneCh)
		}
		s.mu.Unlock()
		return nil
	}

	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil
	}
	if s.spec.Path == "" {
		s.mu.Unlock()
		return errors.New("process path is required")
	}
	s.stopping = false
	s.adopted = false
	s.stopCh = make(chan struct{})
	s.doneCh = make(chan struct{})
	stopCh := s.stopCh
	doneCh := s.doneCh
	s.mu.Unlock()

	if err := s.spawnOnce(); err != nil {
		s.mu.Lock()
		s.lastError = err.Error()
		close(doneCh)
		s.doneCh = nil
		s.mu.Unlock()
		return err
	}

	go s.superviseLoop(ctx, stopCh, doneCh)
	return nil
}

func (s *Supervisor) spawnOnce() error {
	cmd := exec.Command(s.spec.Path, s.spec.Args...)
	if len(s.spec.Env) > 0 {
		cmd.Env = append(os.Environ(), s.spec.Env...)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	s.mu.Lock()
	s.cmd = cmd
	s.pid = cmd.Process.Pid
	s.running = true
	s.writePidFile(s.pid)
	s.mu.Unlock()

	go s.pipeReader(stdout)
	go s.pipeReader(stderr)
	return nil
}

func (s *Supervisor) pipeReader(r io.Reader) {
	sc := bufio.NewScanner(r)
	buf := make([]byte, 0, 16*1024)
	sc.Buffer(buf, 256*1024)
	for sc.Scan() {
		s.appendLog(sc.Text())
	}
}

func (s *Supervisor) watchAdopted(pid int, stopCh, doneCh chan struct{}) {
	defer close(doneCh)
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			if !isPIDAlive(pid) {
				s.mu.Lock()
				s.running = false
				s.pid = 0
				s.removePidFile()
				s.mu.Unlock()
				return
			}
		}
	}
}

func (s *Supervisor) superviseLoop(ctx context.Context, stopCh, doneCh chan struct{}) {
	defer close(doneCh)
	for {
		s.mu.Lock()
		cmd := s.cmd
		s.mu.Unlock()
		if cmd == nil {
			return
		}

		waitErr := cmd.Wait()
		code := 0
		if cmd.ProcessState != nil {
			code = cmd.ProcessState.ExitCode()
		}

		s.mu.Lock()
		s.running = false
		s.lastExitCode = &code
		if waitErr != nil {
			s.lastError = waitErr.Error()
		} else {
			s.lastError = ""
		}
		stopping := s.stopping || ctx.Err() != nil
		canRestart := !stopping && s.restarts < s.spec.Restart.MaxRestarts
		if !canRestart {
			s.pid = 0
			s.cmd = nil
			s.removePidFile()
			s.mu.Unlock()
			return
		}
		s.restarts++
		backoff := s.spec.Restart.Backoff
		if backoff <= 0 {
			backoff = 50 * time.Millisecond
		}
		s.mu.Unlock()

		select {
		case <-stopCh:
			s.mu.Lock()
			s.pid = 0
			s.cmd = nil
			s.removePidFile()
			s.mu.Unlock()
			return
		case <-ctx.Done():
			s.mu.Lock()
			s.pid = 0
			s.cmd = nil
			s.removePidFile()
			s.mu.Unlock()
			return
		case <-time.After(backoff):
		}

		if err := s.spawnOnce(); err != nil {
			s.mu.Lock()
			s.lastError = fmt.Sprintf("restart failed: %v", err)
			s.pid = 0
			s.cmd = nil
			s.removePidFile()
			s.mu.Unlock()
			return
		}
	}
}

func (s *Supervisor) Stop(timeout time.Duration) error {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	s.mu.Lock()
	s.stopping = true
	pid := s.pid
	stopCh := s.stopCh
	doneCh := s.doneCh
	running := s.running
	s.mu.Unlock()

	if stopCh != nil {
		select {
		case <-stopCh:
		default:
			close(stopCh)
		}
	}

	if running && pid > 0 {
		_ = terminatePID(pid)
		if doneCh != nil {
			select {
			case <-doneCh:
			case <-time.After(timeout):
				_ = killPID(pid)
				<-doneCh
			}
		} else {
			deadline := time.Now().Add(timeout)
			for time.Now().Before(deadline) && isPIDAlive(pid) {
				time.Sleep(25 * time.Millisecond)
			}
			if isPIDAlive(pid) {
				_ = killPID(pid)
			}
		}
	} else if doneCh != nil {
		<-doneCh
	}

	s.mu.Lock()
	s.running = false
	s.pid = 0
	s.cmd = nil
	s.removePidFile()
	s.mu.Unlock()
	return nil
}

func (s *Supervisor) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.adopted && s.running && s.pid > 0 && !isPIDAlive(s.pid) {
		s.running = false
		s.pid = 0
		s.removePidFile()
	}
	var exitCopy *int
	if s.lastExitCode != nil {
		v := *s.lastExitCode
		exitCopy = &v
	}
	tailCopy := append([]string(nil), s.logTail...)
	return Status{
		Name:         s.spec.Name,
		Running:      s.running,
		PID:          s.pid,
		Adopted:      s.adopted,
		Restarts:     s.restarts,
		LastExitCode: exitCopy,
		LastError:    s.lastError,
		LogTail:      tailCopy,
	}
}
