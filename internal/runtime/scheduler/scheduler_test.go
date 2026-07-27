package scheduler

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"minego/internal/core"
)

// fakeRepo returns a fixed schedule list.
type fakeRepo struct{ items []core.Schedule }

func (f *fakeRepo) Add(context.Context, core.Schedule) (int64, error) { return 0, nil }
func (f *fakeRepo) List(context.Context) ([]core.Schedule, error)     { return f.items, nil }
func (f *fakeRepo) ListForServer(context.Context, string) ([]core.Schedule, error) {
	return f.items, nil
}
func (f *fakeRepo) Delete(context.Context, int64) error { return nil }

func TestSchedulerFiresEnabledTasks(t *testing.T) {
	var calls int32
	repo := &fakeRepo{items: []core.Schedule{
		{ID: 1, ServerID: "s1", Cron: "@every 1s", Action: "backup", Enabled: true},
		{ID: 2, ServerID: "s2", Cron: "@every 1s", Action: "restart", Enabled: false}, // disabled, must not fire
	}}
	exec := func(action, serverID, command string) error {
		if action == "backup" && serverID == "s1" {
			atomic.AddInt32(&calls, 1)
		}
		if action == "restart" {
			t.Errorf("disabled task fired")
		}
		return nil
	}
	s := New(repo, exec, nil)
	if err := s.Reload(context.Background()); err != nil {
		t.Fatal(err)
	}
	defer s.Stop()

	time.Sleep(2200 * time.Millisecond)
	if atomic.LoadInt32(&calls) < 1 {
		t.Errorf("expected the enabled task to fire, got %d calls", calls)
	}
}

func TestSchedulerBadCronSkipped(t *testing.T) {
	repo := &fakeRepo{items: []core.Schedule{{ID: 1, Cron: "not a cron", Action: "backup", Enabled: true}}}
	s := New(repo, func(string, string, string) error { return nil }, nil)
	if err := s.Reload(context.Background()); err != nil {
		t.Errorf("bad cron should be skipped, not error: %v", err)
	}
	s.Stop()
}
