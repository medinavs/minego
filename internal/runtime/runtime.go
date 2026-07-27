// Package runtime is the composition root for the Minecraft runtime layer. It
// wires the managers together and exposes high-level operations. It depends
// only on core interfaces, so any manager can be swapped without touching this
// facade, and any consumer (Wails, CLI, REST) uses this same API.
package runtime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"minego/internal/core"
	"minego/internal/runtime/backup"
	"minego/internal/runtime/console"
	"minego/internal/runtime/installer"
	"minego/internal/runtime/java"
	"minego/internal/runtime/playit"
	"minego/internal/runtime/process"
	"minego/internal/runtime/provider"
	"minego/internal/runtime/version"
)

// Runtime is the heart of the application: the UI-independent facade over all
// Minecraft operations.
type Runtime struct {
	Root       string
	Java       core.JavaManager
	Versions   core.VersionManager
	Console    core.ConsoleHub
	Process    core.ProcessManager
	Playit     core.PlayitManager
	Content    *provider.Registry
	Backups    *backup.Manager
	cf         *provider.CurseForge
	installers []core.Installer
}

// SetCurseForgeKey enables the CurseForge provider with a user API key.
func (r *Runtime) SetCurseForgeKey(key string) { r.cf.SetKey(key) }

// New builds a Runtime with the default managers rooted at dir.
func New(dir string) *Runtime {
	hub := console.New()
	cf := provider.NewCurseForge()
	return &Runtime{
		Root:     dir,
		Java:     java.New(dir),
		Versions: version.New(),
		Console:  hub,
		Process:  process.New(hub),
		Playit:   playit.New(dir),
		Content:  provider.NewRegistry(provider.NewModrinth(), cf),
		Backups:  backup.New(dir),
		cf:       cf,
		installers: []core.Installer{
			installer.NewVanilla(),
			installer.NewPaper(),
			installer.NewPurpur(),
			installer.NewFabric(),
			installer.NewQuilt(),
			installer.NewForge(),
			installer.NewNeoForge(),
			installer.NewSpigot(),
		},
	}
}

// CreateSpec is the input to CreateServer.
type CreateSpec struct {
	Name      string
	Type      core.ServerType
	MCVersion string
	MemoryMB  int
}

// CreateServer resolves the version, ensures the right Java, installs the
// server software, and returns the ready-to-start Server. It does not persist
// the record — that is the caller's (DB layer's) job.
func (r *Runtime) CreateServer(ctx context.Context, spec CreateSpec) (core.Server, error) {
	if spec.MemoryMB <= 0 {
		spec.MemoryMB = 2048
	}
	if spec.Type == "" {
		spec.Type = core.Vanilla
	}

	dl, err := r.Versions.Resolve(ctx, spec.MCVersion)
	if err != nil {
		return core.Server{}, err
	}

	major := dl.JavaMajor
	if major == 0 {
		major = r.Java.SelectForMC(spec.MCVersion)
	}
	ji, err := r.Java.Ensure(ctx, major)
	if err != nil {
		return core.Server{}, fmt.Errorf("ensure java %d: %w", major, err)
	}

	id := newID(spec.Name)
	srv := core.Server{
		ID:        id,
		Name:      spec.Name,
		Dir:       filepath.Join(r.Root, "servers", id),
		Type:      spec.Type,
		MCVersion: spec.MCVersion,
		MemoryMB:  spec.MemoryMB,
		JavaPath:  ji.Path,
		JarName:   "server.jar",
	}

	inst := r.installerFor(spec.Type)
	if inst == nil {
		return core.Server{}, fmt.Errorf("no installer for server type %q", spec.Type)
	}
	res, err := inst.Install(ctx, core.InstallSpec{Server: srv, Download: dl})
	if err != nil {
		return core.Server{}, err
	}
	srv.LaunchArgs = res.LaunchArgs // empty => default jar launch (Server.Launch)
	return srv, nil
}

// UpdateServer re-installs the latest build of the server's software into its
// existing directory, preserving world and config (installers don't overwrite
// server.properties). Returns the server with possibly-updated LaunchArgs.
// The caller must ensure the server is stopped first.
func (r *Runtime) UpdateServer(ctx context.Context, srv core.Server) (core.Server, error) {
	dl, err := r.Versions.Resolve(ctx, srv.MCVersion)
	if err != nil {
		return srv, err
	}
	inst := r.installerFor(srv.Type)
	if inst == nil {
		return srv, fmt.Errorf("no installer for server type %q", srv.Type)
	}
	res, err := inst.Install(ctx, core.InstallSpec{Server: srv, Download: dl})
	if err != nil {
		return srv, err
	}
	srv.LaunchArgs = res.LaunchArgs
	return srv, nil
}

// Start launches a previously created server.
func (r *Runtime) Start(ctx context.Context, srv core.Server) error {
	return r.Process.Start(ctx, srv)
}

// Stop requests a graceful stop, killing after wait.
func (r *Runtime) Stop(id string, wait time.Duration) error {
	return r.Process.Stop(id, wait)
}

func (r *Runtime) installerFor(t core.ServerType) core.Installer {
	for _, in := range r.installers {
		if in.Supports(t) {
			return in
		}
	}
	return nil
}

// newID makes a filesystem-safe id: slug of the name plus a random suffix.
func newID(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteByte('-')
		}
	}
	slug := strings.Trim(b.String(), "-")
	if slug == "" {
		slug = "server"
	}
	buf := make([]byte, 3)
	_, _ = rand.Read(buf)
	return slug + "-" + hex.EncodeToString(buf)
}
