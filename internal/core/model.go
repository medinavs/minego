// Package core holds the Minecraft runtime's domain models and port
// interfaces. It has no dependencies on any concrete manager, so both the
// managers and any future consumer (Wails UI, CLI, REST API) depend only on
// this leaf package. That is what keeps the runtime decoupled from the UI.
package core

import "time"

// ServerType is the server software flavour.
type ServerType string

const (
	Vanilla  ServerType = "vanilla"
	Paper    ServerType = "paper"
	Purpur   ServerType = "purpur"
	Spigot   ServerType = "spigot"
	Fabric   ServerType = "fabric"
	Quilt    ServerType = "quilt"
	Forge    ServerType = "forge"
	NeoForge ServerType = "neoforge"
)

// Server is a single managed Minecraft server instance.
type Server struct {
	ID        string
	Name      string
	Dir       string // absolute path to the server's working directory
	Type      ServerType
	MCVersion string
	MemoryMB  int
	JavaPath  string    // resolved java executable used to launch this server
	JarName   string    // launch jar relative to Dir (e.g. "server.jar")
	// LaunchArgs are the java args after the memory flags. Empty means the
	// default jar launch: -jar <JarName> nogui. Loaders like Forge/NeoForge set
	// an args-file form (e.g. "@libraries/.../win_args.txt", "nogui").
	LaunchArgs []string
	CreatedAt  time.Time
}

// Launch returns the java args (after memory flags) to start this server.
func (s Server) Launch() []string {
	if len(s.LaunchArgs) > 0 {
		return s.LaunchArgs
	}
	return []string{"-jar", s.JarName, "nogui"}
}

// Schedule is an automated task for a server (restart/backup/etc) on a cron.
type Schedule struct {
	ID       int64  `json:"id"`
	ServerID string `json:"serverID"`
	Cron     string `json:"cron"`    // cron expr or descriptor (@daily, @every 6h)
	Action   string `json:"action"`  // restart|stop|start|backup|command
	Command  string `json:"command"` // used when Action == "command"
	Enabled  bool   `json:"enabled"`
}

// JavaInstall describes one usable Java runtime on this machine.
type JavaInstall struct {
	Path    string // path to the java(.exe) executable
	Major   int    // major version, e.g. 8, 17, 21
	Version string // full version string as reported by `java -version`
	Source  string // "system" or "managed"
}

// VersionInfo is one entry from the Minecraft version manifest.
type VersionInfo struct {
	ID          string
	Type        string // release | snapshot | old_beta | old_alpha
	ReleaseTime time.Time
}

// ServerDownload is everything needed to fetch and verify a server jar.
type ServerDownload struct {
	URL       string
	SHA1      string
	Size      int64
	JavaMajor int // required Java major from Mojang metadata; 0 if unknown
}

// RunState is the lifecycle state of a server process.
type RunState string

const (
	StateStopped  RunState = "stopped"
	StateStarting RunState = "starting"
	StateRunning  RunState = "running"
	StateStopping RunState = "stopping"
	StateCrashed  RunState = "crashed"
)

// ProcessStatus is a snapshot of a running (or last-run) server process.
type ProcessStatus struct {
	State     RunState
	PID       int
	StartedAt time.Time
	ExitCode  int
	ExitErr   string
}

// LogLine is one line of console output.
type LogLine struct {
	Time   time.Time
	Stream string // "out" | "err" | "sys"
	Text   string
}
