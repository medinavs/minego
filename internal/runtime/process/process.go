// Package process implements core.ProcessManager: it launches server JVMs,
// pumps their stdout/stderr into the console hub, and manages their lifecycle.
package process

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"minego/internal/core"
	"minego/internal/sysproc"
)

// Supervisor tracks all running server processes.
type Supervisor struct {
	console core.ConsoleHub
	mu      sync.Mutex
	procs   map[string]*proc

	listenersMu sync.RWMutex
	listeners   []func(id string, status core.ProcessStatus)
}

// OnExit registers a callback fired when any server process exits.
func (s *Supervisor) OnExit(fn func(id string, status core.ProcessStatus)) {
	s.listenersMu.Lock()
	s.listeners = append(s.listeners, fn)
	s.listenersMu.Unlock()
}

func (s *Supervisor) notifyExit(id string, st core.ProcessStatus) {
	s.listenersMu.RLock()
	ls := append([]func(string, core.ProcessStatus){}, s.listeners...)
	s.listenersMu.RUnlock()
	for _, fn := range ls {
		fn(id, st)
	}
}

type proc struct {
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	done    chan struct{}
	stopped bool // set when Stop/Kill was requested, to distinguish crash from clean exit

	mu     sync.Mutex
	status core.ProcessStatus
}

func New(hub core.ConsoleHub) *Supervisor {
	return &Supervisor{console: hub, procs: map[string]*proc{}}
}

func (s *Supervisor) Start(ctx context.Context, srv core.Server) error {
	s.mu.Lock()
	if p, ok := s.procs[srv.ID]; ok && p.running() {
		s.mu.Unlock()
		return fmt.Errorf("server %s already running", srv.ID)
	}
	s.mu.Unlock()

	xmx := fmt.Sprintf("-Xmx%dM", srv.MemoryMB)
	xms := fmt.Sprintf("-Xms%dM", srv.MemoryMB)
	args := append([]string{xmx, xms}, srv.Launch()...)
	cmd := exec.Command(srv.JavaPath, args...)
	cmd.Dir = srv.Dir
	sysproc.Hide(cmd)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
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
		return fmt.Errorf("start jvm: %w", err)
	}

	p := &proc{
		cmd:   cmd,
		stdin: stdin,
		done:  make(chan struct{}),
		status: core.ProcessStatus{
			State:     core.StateRunning,
			PID:       cmd.Process.Pid,
			StartedAt: time.Now(),
		},
	}
	s.mu.Lock()
	s.procs[srv.ID] = p
	s.mu.Unlock()

	go s.pump(srv.ID, stdout, "out")
	go s.pump(srv.ID, stderr, "err")
	go s.wait(srv.ID, p)

	s.sys(srv.ID, "server starting (pid "+strconv.Itoa(cmd.Process.Pid)+")")
	return nil
}

func (s *Supervisor) pump(id string, r io.Reader, stream string) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		s.console.Publish(id, core.LogLine{Time: time.Now(), Stream: stream, Text: sc.Text()})
	}
}

func (s *Supervisor) wait(id string, p *proc) {
	err := p.cmd.Wait()
	p.mu.Lock()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			p.status.ExitCode = ee.ExitCode()
		}
		p.status.ExitErr = err.Error()
	}
	if p.stopped || p.status.ExitCode == 0 {
		p.status.State = core.StateStopped
	} else {
		p.status.State = core.StateCrashed
	}
	state := p.status.State
	final := p.status
	p.mu.Unlock()
	close(p.done)
	s.sys(id, "server exited ("+string(state)+")")
	s.notifyExit(id, final)
}

// Stop asks the server to stop gracefully, killing it if it does not exit
// within wait.
func (s *Supervisor) Stop(id string, wait time.Duration) error {
	p, err := s.get(id)
	if err != nil {
		return err
	}
	if !p.running() {
		return nil
	}
	p.mu.Lock()
	p.stopped = true
	p.status.State = core.StateStopping
	p.mu.Unlock()

	_, _ = io.WriteString(p.stdin, "stop\n")
	select {
	case <-p.done:
		return nil
	case <-time.After(wait):
		return s.Kill(id)
	}
}

func (s *Supervisor) Kill(id string) error {
	p, err := s.get(id)
	if err != nil {
		return err
	}
	p.mu.Lock()
	p.stopped = true
	p.mu.Unlock()
	if p.cmd.Process == nil {
		return nil
	}
	return p.cmd.Process.Kill()
}

func (s *Supervisor) Send(id, command string) error {
	p, err := s.get(id)
	if err != nil {
		return err
	}
	if !p.running() {
		return fmt.Errorf("server %s not running", id)
	}
	_, err = io.WriteString(p.stdin, command+"\n")
	return err
}

func (s *Supervisor) Status(id string) core.ProcessStatus {
	p, err := s.get(id)
	if err != nil {
		return core.ProcessStatus{State: core.StateStopped}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.status
}

func (s *Supervisor) get(id string) (*proc, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.procs[id]
	if !ok {
		return nil, fmt.Errorf("server %s not started", id)
	}
	return p, nil
}

func (s *Supervisor) sys(id, msg string) {
	s.console.Publish(id, core.LogLine{Time: time.Now(), Stream: "sys", Text: msg})
}

func (p *proc) running() bool {
	select {
	case <-p.done:
		return false
	default:
		return true
	}
}
