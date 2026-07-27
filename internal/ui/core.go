// Package ui is the Wails binding layer, split into domain sub-packages
// (servers, files, content, players, ops, playit, system). Each exposes a
// handler struct bound to the frontend; all logic lives in internal/runtime and
// internal/app — these handlers only translate calls.
//
// Core is the shared kernel every domain handler holds: the app context, the
// runtime + service dependencies, and the cross-cutting helpers/state (console
// forwarding, online-player tracking, notifications) that more than one domain
// touches.
package ui

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/gen2brain/beeep"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"minego/internal/app"
	"minego/internal/core"
	"minego/internal/runtime"
)

type Core struct {
	Ctx      context.Context
	Root     string
	RT       *runtime.Runtime
	Servers  *app.ServerService
	Settings core.SettingsRepository
	Log      *slog.Logger
	IconPath string // on-disk app icon shown in desktop notifications

	mu      sync.Mutex
	subs    map[string]struct{}        // servers with an attached console forwarder
	players map[string]map[string]bool // serverID -> online player set
}

func NewCore(root string, rt *runtime.Runtime, servers *app.ServerService, settings core.SettingsRepository, log *slog.Logger) *Core {
	return &Core{
		Root: root, RT: rt, Servers: servers, Settings: settings, Log: log,
		subs: map[string]struct{}{}, players: map[string]map[string]bool{},
	}
}

// Emit forwards a Wails event to the frontend.
func (c *Core) Emit(event string, data any) { wruntime.EventsEmit(c.Ctx, event, data) }

// Notify shows a desktop notification (best effort), branded with the Minego
// name (beeep.AppName, set at startup) and icon.
func (c *Core) Notify(title, body string) {
	if err := beeep.Notify(title, body, c.IconPath); err != nil {
		c.Log.Warn("notify failed", "err", err)
	}
}

func (c *Core) ServerName(id string) string {
	if v, err := c.Servers.Get(c.Ctx, id); err == nil {
		return v.Name
	}
	return "Server"
}

// ServerDir resolves a server's absolute working directory from its id.
func (c *Core) ServerDir(id string) (string, error) {
	v, err := c.Servers.Get(c.Ctx, id)
	if err != nil {
		return "", err
	}
	return v.Dir, nil
}

// AttachConsole forwards a server's console lines to the frontend as
// "console:<id>" events. Idempotent per server for the app's lifetime.
func (c *Core) AttachConsole(id string) {
	c.mu.Lock()
	if _, ok := c.subs[id]; ok {
		c.mu.Unlock()
		return
	}
	c.subs[id] = struct{}{}
	c.mu.Unlock()

	ch, _ := c.RT.Console.Subscribe(id)
	go func() {
		for line := range ch {
			c.trackPlayer(id, line.Text)
			c.Emit("console:"+id, line)
		}
	}()
}

// join/leave lines look like: "[12:00:00] [Server thread/INFO]: Steve joined the game"
var joinRe = regexp.MustCompile(`: ([A-Za-z0-9_]{1,16}) joined the game`)
var leaveRe = regexp.MustCompile(`: ([A-Za-z0-9_]{1,16}) left the game`)

// trackPlayer updates the online set from one console line and notifies on
// join/leave. Notifications fire outside the lock (beeep can block).
func (c *Core) trackPlayer(id, text string) {
	c.mu.Lock()
	if c.players[id] == nil {
		c.players[id] = map[string]bool{}
	}
	var joined, left string
	if m := joinRe.FindStringSubmatch(text); m != nil {
		c.players[id][m[1]] = true
		joined = m[1]
	} else if m := leaveRe.FindStringSubmatch(text); m != nil {
		delete(c.players[id], m[1])
		left = m[1]
	}
	c.mu.Unlock()

	switch {
	case joined != "":
		c.Notify(c.ServerName(id), joined+" joined the game")
	case left != "":
		c.Notify(c.ServerName(id), left+" left the game")
	}
}

// ClearPlayers drops a server's online set (called on process exit).
func (c *Core) ClearPlayers(id string) {
	c.mu.Lock()
	delete(c.players, id)
	c.mu.Unlock()
}

// OnlinePlayers returns the currently-connected players (from console tracking).
func (c *Core) OnlinePlayers(id string) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []string
	for p := range c.players[id] {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// DefaultRAM is the configured default heap (MB) for new servers.
func (c *Core) DefaultRAM() int {
	if v, ok, _ := c.Settings.Get(c.Ctx, "default_ram"); ok {
		if n := atoiSafe(v); n > 0 {
			return n
		}
	}
	return 2048
}

// NewID makes a filesystem-safe id: slug of name + random suffix.
func (c *Core) NewID(name string) string {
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

// ServersDir is where server instances live on disk.
func (c *Core) ServersDir() string { return filepath.Join(c.Root, "servers") }

func atoiSafe(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	return n
}
