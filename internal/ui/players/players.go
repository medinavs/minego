// Package players holds player-management bindings: online list (from console
// tracking), whitelist/ops (read from JSON), and moderation via console commands.
package players

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"minego/internal/ui"
)

type Players struct{ c *ui.Core }

func New(c *ui.Core) *Players { return &Players{c: c} }

// OnlinePlayers returns the currently-connected players (from console tracking).
func (p *Players) OnlinePlayers(id string) []string { return p.c.OnlinePlayers(id) }

// Moderation — all issued as console commands.
func (p *Players) KickPlayer(id, name string) error   { return p.c.Servers.Send(id, "kick "+name) }
func (p *Players) BanPlayer(id, name string) error    { return p.c.Servers.Send(id, "ban "+name) }
func (p *Players) PardonPlayer(id, name string) error { return p.c.Servers.Send(id, "pardon "+name) }
func (p *Players) OpPlayer(id, name string) error     { return p.c.Servers.Send(id, "op "+name) }
func (p *Players) DeopPlayer(id, name string) error   { return p.c.Servers.Send(id, "deop "+name) }
func (p *Players) WhitelistAdd(id, name string) error { return p.c.Servers.Send(id, "whitelist add "+name) }
func (p *Players) WhitelistRemove(id, name string) error {
	return p.c.Servers.Send(id, "whitelist remove "+name)
}

// Player actions (vanilla 1.13+ command syntax; effects hidden with particles off).
func (p *Players) KillPlayer(id, name string) error { return p.c.Servers.Send(id, "kill "+name) }

// HealPlayer restores full health via a strong instant-health effect.
func (p *Players) HealPlayer(id, name string) error {
	return p.c.Servers.Send(id, "effect give "+name+" minecraft:instant_health 1 10 true")
}

// FeedPlayer fills hunger + saturation via a strong saturation effect.
func (p *Players) FeedPlayer(id, name string) error {
	return p.c.Servers.Send(id, "effect give "+name+" minecraft:saturation 1 20 true")
}

// StarvePlayer drains hunger over time via a hunger effect.
func (p *Players) StarvePlayer(id, name string) error {
	return p.c.Servers.Send(id, "effect give "+name+" minecraft:hunger 30 10 true")
}

// coord accepts an absolute number or a relative ~/^ offset (Minecraft syntax).
var coord = regexp.MustCompile(`^[~^]?-?\d*\.?\d*$`)

// TeleportPlayer teleports a player to X Y Z (each absolute or ~/^ relative).
func (p *Players) TeleportPlayer(id, name, x, y, z string) error {
	for _, c := range []string{x, y, z} {
		if c == "" || !coord.MatchString(c) {
			return fmt.Errorf("invalid coordinate %q (use a number, or ~ / ^ for relative)", c)
		}
	}
	return p.c.Servers.Send(id, "tp "+name+" "+x+" "+y+" "+z)
}

// GetWhitelist / GetOps read the on-disk lists (names only).
func (p *Players) GetWhitelist(id string) ([]string, error) { return p.readNameList(id, "whitelist.json") }
func (p *Players) GetOps(id string) ([]string, error)       { return p.readNameList(id, "ops.json") }

func (p *Players) readNameList(id, file string) ([]string, error) {
	dir, err := p.c.ServerDir(id)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(filepath.Join(dir, file))
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	var entries []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(b, &entries); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Name)
	}
	return out, nil
}
