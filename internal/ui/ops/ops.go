// Package ops holds operational bindings: backups, the task scheduler, live
// metrics + history, and crash diagnosis. It owns the scheduler and the
// process-exit handler (crash diagnosis + desktop notifications).
package ops

import (
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/process"

	"minego/internal/core"
	"minego/internal/runtime/backup"
	"minego/internal/runtime/crash"
	"minego/internal/runtime/scheduler"
	"minego/internal/ui"
)

type Ops struct {
	c         *ui.Core
	schedules core.ScheduleRepository
	sched     *scheduler.Scheduler

	mu           sync.Mutex
	procCache    map[int32]*process.Process
	metricsHist  map[string][]Metrics
	healAttempts map[string]int // serverID -> auto-heal restarts this session
}

func New(c *ui.Core, schedules core.ScheduleRepository) *Ops {
	o := &Ops{
		c: c, schedules: schedules,
		procCache: map[int32]*process.Process{}, metricsHist: map[string][]Metrics{},
		healAttempts: map[string]int{},
	}
	o.sched = scheduler.New(schedules, o.runScheduledAction, c.Log)
	return o
}

// Start wires process-exit handling and (re)loads scheduled tasks. Called on
// app startup once the context exists.
func (o *Ops) Start() {
	o.c.RT.Process.OnExit(func(id string, st core.ProcessStatus) {
		o.c.ClearPlayers(id)
		name := o.c.ServerName(id)
		if st.State == core.StateCrashed {
			if o.autoHeal(id, name) {
				return // disabled client-only mods and restarted; skip crash notice
			}
			diag := crash.Diagnose(o.c.RT.Console.History(id))
			o.c.Emit("server:crashed", map[string]any{"id": id, "diagnosis": diag})
			msg := "Server crashed"
			if len(diag) > 0 {
				msg = diag[0].Cause + " — " + diag[0].Suggestion
			}
			o.c.Notify("⚠ "+name+" crashed", msg)
		} else {
			o.c.Emit("server:stopped", id)
			o.c.Notify(name+" stopped", "The server has shut down.")
		}
	})
	if err := o.sched.Reload(o.c.Ctx); err != nil {
		o.c.Log.Warn("scheduler reload failed", "err", err)
	}
}

// Stop halts the scheduler (called on app shutdown).
func (o *Ops) Stop() { o.sched.Stop() }

// --- Scheduler ---

// runScheduledAction is the scheduler's Executor: maps an action name to an op.
func (o *Ops) runScheduledAction(action, serverID, command string) error {
	switch action {
	case "start":
		return o.c.Servers.Start(o.c.Ctx, serverID)
	case "stop":
		return o.c.Servers.Stop(serverID, 30*time.Second)
	case "restart":
		return o.c.Servers.Restart(o.c.Ctx, serverID, 30*time.Second)
	case "backup":
		_, err := o.CreateBackup(serverID)
		return err
	case "command":
		return o.c.Servers.Send(serverID, command)
	default:
		return nil
	}
}

func (o *Ops) ListSchedules(serverID string) ([]core.Schedule, error) {
	return o.schedules.ListForServer(o.c.Ctx, serverID)
}

func (o *Ops) AddSchedule(s core.Schedule) error {
	if _, err := o.schedules.Add(o.c.Ctx, s); err != nil {
		return err
	}
	return o.sched.Reload(o.c.Ctx)
}

func (o *Ops) DeleteSchedule(id int64) error {
	if err := o.schedules.Delete(o.c.Ctx, id); err != nil {
		return err
	}
	return o.sched.Reload(o.c.Ctx)
}

// CrashDiagnosis returns fix suggestions from a server's recent console output.
func (o *Ops) CrashDiagnosis(id string) []crash.Diagnosis {
	return crash.Diagnose(o.c.RT.Console.History(id))
}

// --- Backups ---

func (o *Ops) ListBackups(id string) ([]backup.Info, error) { return o.c.RT.Backups.List(id) }

// CreateBackup stops the server (if running), snapshots it, restarts if it was
// running, and prunes to the last 10.
func (o *Ops) CreateBackup(id string) (backup.Info, error) {
	v, err := o.c.Servers.Get(o.c.Ctx, id)
	if err != nil {
		return backup.Info{}, err
	}
	wasRunning := v.Status.State == core.StateRunning
	if wasRunning {
		_ = o.c.Servers.Stop(id, 30*time.Second)
	}
	info, err := o.c.RT.Backups.Create(v.Server)
	if wasRunning {
		_ = o.c.Servers.Start(o.c.Ctx, id)
		o.c.AttachConsole(id)
	}
	if err != nil {
		return backup.Info{}, err
	}
	_ = o.c.RT.Backups.Prune(id, 10)
	o.c.Notify("Backup complete", v.Name+" → "+info.Name)
	return info, nil
}

func (o *Ops) RestoreBackup(id, name string) error {
	v, err := o.c.Servers.Get(o.c.Ctx, id)
	if err != nil {
		return err
	}
	_ = o.c.Servers.Stop(id, 30*time.Second)
	return o.c.RT.Backups.Restore(v.Server, name)
}

func (o *Ops) DeleteBackup(id, name string) error { return o.c.RT.Backups.Delete(id, name) }

// --- Live metrics ---

// Metrics is a point-in-time performance sample for a running server.
type Metrics struct {
	State      string  `json:"state"`
	CPUPercent float64 `json:"cpuPercent"`
	RAMMB      uint64  `json:"ramMB"`
	Threads    int     `json:"threads"`
	UptimeSec  int64   `json:"uptimeSec"`
}

// ServerMetrics samples CPU/RAM/threads/uptime for a server's JVM process.
func (o *Ops) ServerMetrics(id string) Metrics {
	st := o.c.RT.Process.Status(id)
	m := Metrics{State: string(st.State)}
	if st.State != core.StateRunning || st.PID == 0 {
		return m
	}
	m.UptimeSec = int64(time.Since(st.StartedAt).Seconds())
	p := o.procFor(int32(st.PID))
	if p == nil {
		return m
	}
	if pct, err := p.CPUPercent(); err == nil {
		m.CPUPercent = pct
	}
	if mi, err := p.MemoryInfo(); err == nil {
		m.RAMMB = mi.RSS / 1048576
	}
	if n, err := p.NumThreads(); err == nil {
		m.Threads = int(n)
	}
	o.recordMetric(id, m)
	return m
}

const metricsHistCap = 120 // ~5 min at a 2.5s poll

func (o *Ops) recordMetric(id string, m Metrics) {
	o.mu.Lock()
	defer o.mu.Unlock()
	h := append(o.metricsHist[id], m)
	if len(h) > metricsHistCap {
		h = h[len(h)-metricsHistCap:]
	}
	o.metricsHist[id] = h
}

// MetricsHistory returns recent samples for drawing charts.
func (o *Ops) MetricsHistory(id string) []Metrics {
	o.mu.Lock()
	defer o.mu.Unlock()
	out := make([]Metrics, len(o.metricsHist[id]))
	copy(out, o.metricsHist[id])
	return out
}

// procFor caches gopsutil process handles so CPUPercent measures deltas between
// polls rather than always returning 0.
func (o *Ops) procFor(pid int32) *process.Process {
	o.mu.Lock()
	defer o.mu.Unlock()
	if p, ok := o.procCache[pid]; ok {
		return p
	}
	p, err := process.NewProcess(pid)
	if err != nil {
		return nil
	}
	o.procCache[pid] = p
	return p
}
