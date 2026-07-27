// Package servers holds the server lifecycle bindings (create/start/stop/…,
// rename, duplicate, import/export, console).
package servers

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"minego/internal/app"
	"minego/internal/core"
	"minego/internal/runtime"
	"minego/internal/runtime/files"
	"minego/internal/runtime/importer"
	"minego/internal/runtime/installer"
	"minego/internal/ui"
)

type Servers struct{ c *ui.Core }

func New(c *ui.Core) *Servers { return &Servers{c: c} }

// CreateReq is the create-server wizard payload.
type CreateReq struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	MCVersion string `json:"mcVersion"`
	MemoryMB  int    `json:"memoryMB"`
}

func (s *Servers) CreateServer(req CreateReq) (core.Server, error) {
	return s.c.Servers.Create(s.c.Ctx, runtime.CreateSpec{
		Name:      req.Name,
		Type:      core.ServerType(req.Type),
		MCVersion: req.MCVersion,
		MemoryMB:  req.MemoryMB,
	})
}

func (s *Servers) ListServers() ([]app.ServerView, error) { return s.c.Servers.List(s.c.Ctx) }

func (s *Servers) StartServer(id string) error {
	if err := s.c.Servers.Start(s.c.Ctx, id); err != nil {
		return err
	}
	s.c.AttachConsole(id)
	return nil
}

func (s *Servers) StopServer(id string) error { return s.c.Servers.Stop(id, 30*time.Second) }

func (s *Servers) RestartServer(id string) error {
	if err := s.c.Servers.Restart(s.c.Ctx, id, 30*time.Second); err != nil {
		return err
	}
	s.c.AttachConsole(id)
	return nil
}

func (s *Servers) KillServer(id string) error   { return s.c.Servers.Kill(id) }
func (s *Servers) DeleteServer(id string) error { return s.c.Servers.Delete(s.c.Ctx, id) }
func (s *Servers) UpdateServer(id string) error { return s.c.Servers.Update(s.c.Ctx, id) }

func (s *Servers) RenameServer(id, name string) error { return s.c.Servers.Rename(s.c.Ctx, id, name) }

// DuplicateServer clones a server's files into a fresh instance (new id + dir),
// keeping the same software/version. The copy is offline; start it manually.
func (s *Servers) DuplicateServer(id, newName string) (core.Server, error) {
	v, err := s.c.Servers.Get(s.c.Ctx, id)
	if err != nil {
		return core.Server{}, err
	}
	if newName == "" {
		newName = v.Name + " copy"
	}
	newSrv := v.Server
	newSrv.ID = s.c.NewID(newName)
	newSrv.Name = newName
	newSrv.Dir = filepath.Join(s.c.ServersDir(), newSrv.ID)
	newSrv.CreatedAt = time.Time{}
	if err := files.CopyDir(v.Dir, newSrv.Dir); err != nil {
		return core.Server{}, err
	}
	if err := s.c.Servers.Register(s.c.Ctx, newSrv); err != nil {
		_ = os.RemoveAll(newSrv.Dir)
		return core.Server{}, err
	}
	return newSrv, nil
}

func (s *Servers) SendCommand(id, command string) error { return s.c.Servers.Send(id, command) }

func (s *Servers) ConsoleHistory(id string) []core.LogLine { return s.c.Servers.Console().History(id) }

// ImportServer lets the user pick an existing server folder, copies it into the
// data directory, auto-detects its type/version, and registers it.
func (s *Servers) ImportServer() (core.Server, error) {
	src, err := wruntime.OpenDirectoryDialog(s.c.Ctx, wruntime.OpenDialogOptions{Title: "Select a server folder to import"})
	if err != nil || src == "" {
		return core.Server{}, err
	}
	name := filepath.Base(src)
	det := importer.Detect(src)

	id := s.c.NewID(name)
	dst := filepath.Join(s.c.ServersDir(), id)
	if err := files.CopyDir(src, dst); err != nil {
		return core.Server{}, err
	}
	// Accept the EULA (self-hosting via Minego), as we do for created servers —
	// server packs ship without an accepted eula.txt and refuse to start.
	_ = os.WriteFile(filepath.Join(dst, "eula.txt"), []byte("# accepted via Minego\neula=true\n"), 0o644)

	srv := core.Server{
		ID: id, Name: name, Dir: dst, Type: det.Type, MCVersion: det.MCVersion,
		MemoryMB: s.c.DefaultRAM(), JarName: det.JarName, LaunchArgs: det.LaunchArgs,
	}
	// Java, if we know the version (needed to run a server-pack installer too).
	if srv.MCVersion != "" {
		if major := s.c.RT.Java.SelectForMC(srv.MCVersion); major > 0 {
			if ji, err := s.c.RT.Java.Ensure(s.c.Ctx, major); err == nil {
				srv.JavaPath = ji.Path
			}
		}
	}
	// Forge/NeoForge server pack: run its bundled installer to generate the
	// launch args (the pack ships the installer un-run).
	if det.InstallerJar != "" {
		if srv.JavaPath == "" {
			return core.Server{}, fmt.Errorf("couldn't determine Java for MC %q to set up this server pack", srv.MCVersion)
		}
		installArg := "--installServer"
		if det.Type == core.NeoForge {
			installArg = "--install-server"
		}
		s.c.Notify("Setting up "+name, "Running the server pack installer — this can take a minute…")
		args, err := installer.SetupServerPack(s.c.Ctx, srv.JavaPath, dst, det.InstallerJar, installArg)
		if err != nil {
			return core.Server{}, fmt.Errorf("set up server pack: %w", err)
		}
		srv.LaunchArgs = args
		srv.JarName = ""
	}
	if srv.JarName == "" && len(srv.LaunchArgs) == 0 {
		srv.JarName = "server.jar"
	}
	if err := s.c.Servers.Register(s.c.Ctx, srv); err != nil {
		return core.Server{}, err
	}
	s.c.Notify("Server imported", name+" ("+string(det.Type)+")")
	return srv, nil
}

// ExportServer zips a server directory to a user-chosen location.
func (s *Servers) ExportServer(id string) error {
	v, err := s.c.Servers.Get(s.c.Ctx, id)
	if err != nil {
		return err
	}
	dst, err := wruntime.SaveFileDialog(s.c.Ctx, wruntime.SaveDialogOptions{
		Title: "Export server", DefaultFilename: v.Name + ".zip",
	})
	if err != nil || dst == "" {
		return err
	}
	return files.ZipDir(v.Dir, dst)
}

// StopAll stops any running servers (called on app shutdown to avoid orphan JVMs).
func (s *Servers) StopAll() {
	views, _ := s.c.Servers.List(s.c.Ctx)
	for _, v := range views {
		if v.Status.State == core.StateRunning || v.Status.State == core.StateStarting {
			_ = s.c.Servers.Stop(v.ID, 20*time.Second)
		}
	}
}
