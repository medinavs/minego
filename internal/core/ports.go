package core

import (
	"context"
	"errors"
	"time"
)

// VersionManager lists installable Minecraft versions and resolves the
// concrete download for one of them.
type VersionManager interface {
	List(ctx context.Context) ([]VersionInfo, error)
	Resolve(ctx context.Context, id string) (ServerDownload, error)
}

// JavaManager detects, installs, and picks Java runtimes.
type JavaManager interface {
	Detect(ctx context.Context) ([]JavaInstall, error)
	// Ensure returns a Java install of the given major version, downloading
	// and installing one if none is present.
	Ensure(ctx context.Context, major int) (JavaInstall, error)
	// SelectForMC returns the required Java major for a Minecraft version,
	// used as a fallback when Mojang metadata omits it.
	SelectForMC(mcVersion string) int
}

// InstallSpec is the input to an Installer.
type InstallSpec struct {
	Server   Server
	Download ServerDownload
}

// InstallResult reports how the installed server should be launched. A zero
// value means the default jar launch (see Server.Launch).
type InstallResult struct {
	LaunchArgs []string
}

// Installer installs one or more server flavours into a server directory.
// New flavours (Paper, Fabric, Forge, …) are added as additional Installers
// registered with the runtime — no existing code changes.
type Installer interface {
	Supports(t ServerType) bool
	Install(ctx context.Context, spec InstallSpec) (InstallResult, error)
}

// ProcessManager supervises server processes.
type ProcessManager interface {
	Start(ctx context.Context, s Server) error
	Stop(id string, wait time.Duration) error
	Kill(id string) error
	Send(id, command string) error
	Status(id string) ProcessStatus
	// OnExit registers a callback invoked whenever a server process exits, with
	// its final status (State is StateStopped or StateCrashed).
	OnExit(fn func(id string, status ProcessStatus))
}

// ServerRepository persists server records (repository pattern). Save is an
// upsert keyed on Server.ID.
type ServerRepository interface {
	Save(ctx context.Context, s Server) error
	Get(ctx context.Context, id string) (Server, error)
	List(ctx context.Context) ([]Server, error)
	Delete(ctx context.Context, id string) error
}

// ScheduleRepository persists automated task schedules.
type ScheduleRepository interface {
	Add(ctx context.Context, s Schedule) (int64, error)
	List(ctx context.Context) ([]Schedule, error)
	ListForServer(ctx context.Context, serverID string) ([]Schedule, error)
	Delete(ctx context.Context, id int64) error
}

// SettingsRepository is a key/value store for application settings.
type SettingsRepository interface {
	Get(ctx context.Context, key string) (value string, ok bool, err error)
	Set(ctx context.Context, key, value string) error
	All(ctx context.Context) (map[string]string, error)
}

// ErrNotFound is returned by repositories when a record does not exist.
var ErrNotFound = errors.New("not found")

// PlayitStatus is a snapshot of the playit.gg integration state.
type PlayitStatus struct {
	Installed bool `json:"installed"` // agent binary present
	Authed    bool `json:"authed"`    // account linked (secret stored)
	Running   bool `json:"running"`   // agent process running
}

// PlayitManager manages the playit.gg tunnel agent.
type PlayitManager interface {
	Status(ctx context.Context) PlayitStatus
	Ensure(ctx context.Context) error
	StartClaim(ctx context.Context) (url string, err error)
	CompleteClaim(ctx context.Context) error
	PrepareTunnel(ctx context.Context, name string) (address string, err error)
	Start(ctx context.Context) error
	Stop() error
}

// ConsoleHub is the pub/sub for console output. Subscribe returns a channel
// and a cancel func the caller must invoke to unsubscribe.
type ConsoleHub interface {
	Subscribe(id string) (<-chan LogLine, func())
	History(id string) []LogLine
	Publish(id string, line LogLine)
}
