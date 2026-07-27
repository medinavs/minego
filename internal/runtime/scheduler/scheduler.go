// Package scheduler runs automated per-server tasks on cron schedules. It reads
// schedules from a repository and dispatches actions through an Executor, so it
// stays decoupled from how those actions are actually performed.
package scheduler

import (
	"context"
	"log/slog"
	"sync"

	"github.com/robfig/cron/v3"

	"minego/internal/core"
)

// Executor performs a scheduled action for a server.
type Executor func(action, serverID, command string) error

// Scheduler owns a cron runtime and rebuilds it from the repo on every change.
type Scheduler struct {
	repo core.ScheduleRepository
	exec Executor
	log  *slog.Logger

	mu   sync.Mutex
	cron *cron.Cron
}

func New(repo core.ScheduleRepository, exec Executor, log *slog.Logger) *Scheduler {
	if log == nil {
		log = slog.Default()
	}
	return &Scheduler{repo: repo, exec: exec, log: log}
}

// Reload rebuilds the cron runtime from all enabled schedules. Safe to call
// after any add/delete.
func (s *Scheduler) Reload(ctx context.Context) error {
	schedules, err := s.repo.List(ctx)
	if err != nil {
		return err
	}
	c := cron.New()
	for _, sc := range schedules {
		if !sc.Enabled {
			continue
		}
		sc := sc // capture
		if _, err := c.AddFunc(sc.Cron, func() {
			s.log.Info("running scheduled task", "server", sc.ServerID, "action", sc.Action, "cron", sc.Cron)
			if err := s.exec(sc.Action, sc.ServerID, sc.Command); err != nil {
				s.log.Error("scheduled task failed", "server", sc.ServerID, "action", sc.Action, "err", err)
			}
		}); err != nil {
			s.log.Warn("invalid cron, skipping", "cron", sc.Cron, "err", err)
		}
	}
	s.mu.Lock()
	old := s.cron
	s.cron = c
	s.mu.Unlock()
	if old != nil {
		old.Stop()
	}
	c.Start()
	return nil
}

// Stop halts the cron runtime.
func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cron != nil {
		s.cron.Stop()
	}
}
