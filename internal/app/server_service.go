// Package app holds application services that orchestrate the runtime and the
// persistence layer. This is the API the UI (or a future CLI/REST) drives.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"minego/internal/core"
	"minego/internal/runtime"
)

// ServerService is the use-case layer for managing servers: it creates them via
// the runtime and persists them via the repository, and exposes lifecycle
// operations that keep both in sync.
type ServerService struct {
	rt   *runtime.Runtime
	repo core.ServerRepository
	log  *slog.Logger
}

func NewServerService(rt *runtime.Runtime, repo core.ServerRepository, log *slog.Logger) *ServerService {
	if log == nil {
		log = slog.Default()
	}
	return &ServerService{rt: rt, repo: repo, log: log}
}

// ServerView is a server record plus its live process status, for display.
type ServerView struct {
	core.Server
	Status core.ProcessStatus
}

// Create builds the server via the runtime and persists it.
func (s *ServerService) Create(ctx context.Context, spec runtime.CreateSpec) (core.Server, error) {
	s.log.Info("creating server", "name", spec.Name, "mc", spec.MCVersion, "type", spec.Type)
	srv, err := s.rt.CreateServer(ctx, spec)
	if err != nil {
		return core.Server{}, err
	}
	srv.CreatedAt = time.Now()
	if err := s.repo.Save(ctx, srv); err != nil {
		return core.Server{}, fmt.Errorf("persist server: %w", err)
	}
	s.log.Info("server created", "id", srv.ID, "dir", srv.Dir)
	return srv, nil
}

// Register persists a pre-built server record (e.g. an imported server) without
// running an installer.
func (s *ServerService) Register(ctx context.Context, srv core.Server) error {
	if srv.CreatedAt.IsZero() {
		srv.CreatedAt = time.Now()
	}
	s.log.Info("registering server", "id", srv.ID, "type", srv.Type)
	return s.repo.Save(ctx, srv)
}

// List returns all persisted servers with their current runtime status.
func (s *ServerService) List(ctx context.Context) ([]ServerView, error) {
	servers, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ServerView, 0, len(servers))
	for _, srv := range servers {
		out = append(out, ServerView{Server: srv, Status: s.rt.Process.Status(srv.ID)})
	}
	return out, nil
}

func (s *ServerService) Get(ctx context.Context, id string) (ServerView, error) {
	srv, err := s.repo.Get(ctx, id)
	if err != nil {
		return ServerView{}, err
	}
	return ServerView{Server: srv, Status: s.rt.Process.Status(id)}, nil
}

func (s *ServerService) Start(ctx context.Context, id string) error {
	srv, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	s.log.Info("starting server", "id", id)
	return s.rt.Start(ctx, srv)
}

func (s *ServerService) Stop(id string, wait time.Duration) error {
	s.log.Info("stopping server", "id", id)
	return s.rt.Stop(id, wait)
}

func (s *ServerService) Restart(ctx context.Context, id string, wait time.Duration) error {
	if err := s.rt.Stop(id, wait); err != nil {
		return err
	}
	return s.Start(ctx, id)
}

// Update stops the server, re-installs the latest build of its software, and
// persists any launch changes. World and config are preserved.
func (s *ServerService) Update(ctx context.Context, id string) error {
	srv, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	_ = s.rt.Stop(id, 30*time.Second) // best effort
	s.log.Info("updating server software", "id", id, "type", srv.Type)
	updated, err := s.rt.UpdateServer(ctx, srv)
	if err != nil {
		return err
	}
	return s.repo.Save(ctx, updated)
}

// Rename changes a server's display name only (id and dir are stable).
func (s *ServerService) Rename(ctx context.Context, id, name string) error {
	srv, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	srv.Name = name
	return s.repo.Save(ctx, srv)
}

func (s *ServerService) Kill(id string) error { return s.rt.Process.Kill(id) }

func (s *ServerService) Send(id, command string) error { return s.rt.Process.Send(id, command) }

// Delete stops the server (if running), removes its files, and deletes the record.
func (s *ServerService) Delete(ctx context.Context, id string) error {
	srv, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	_ = s.rt.Stop(id, 15*time.Second) // best effort; ignore "not started"
	if err := os.RemoveAll(srv.Dir); err != nil {
		return fmt.Errorf("remove server files: %w", err)
	}
	s.log.Info("deleting server", "id", id, "dir", srv.Dir)
	return s.repo.Delete(ctx, id)
}

// Console exposes the runtime's console hub for subscription/history.
func (s *ServerService) Console() core.ConsoleHub { return s.rt.Console }
