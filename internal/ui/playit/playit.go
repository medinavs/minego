// Package playit holds the Playit.gg tunnel bindings.
package playit

import (
	"context"
	"errors"
	"fmt"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"minego/internal/core"
	rplayit "minego/internal/runtime/playit"
	"minego/internal/ui"
)

type Playit struct{ c *ui.Core }

func New(c *ui.Core) *Playit { return &Playit{c: c} }

func (p *Playit) PlayitStatus() core.PlayitStatus { return p.c.RT.Playit.Status(p.c.Ctx) }

// PlayitConnect starts the claim flow, returns the URL to open, and completes
// the claim in the background — emitting "playit:authed" (or "playit:error")
// when the user approves or the wait times out.
func (p *Playit) PlayitConnect() (string, error) {
	url, err := p.c.RT.Playit.StartClaim(p.c.Ctx)
	if err != nil {
		return "", err
	}
	go func() {
		if err := p.c.RT.Playit.CompleteClaim(context.Background()); err != nil {
			p.c.Emit("playit:error", err.Error())
			return
		}
		p.c.Emit("playit:authed", true)
	}()
	return url, nil
}

// PlayitEnable brings the agent online and returns the public address of an
// existing tunnel. If the account has no tunnel yet, it opens the playit.gg
// tunnels page (creating one there is a one-time step — playit's API no longer
// lets the agent create tunnels itself) and returns guidance.
func (p *Playit) PlayitEnable(serverID string) (string, error) {
	view, err := p.c.Servers.Get(p.c.Ctx, serverID)
	if err != nil {
		return "", err
	}
	addr, err := p.c.RT.Playit.PrepareTunnel(p.c.Ctx, view.Name)
	if errors.Is(err, rplayit.ErrNoTunnel) {
		wruntime.BrowserOpenURL(p.c.Ctx, "https://playit.gg/account/tunnels")
		return "", fmt.Errorf("Agent is online. Add one TCP tunnel pointing to 127.0.0.1:25565 on the page that just opened, then click Enable Sharing again to get your address.")
	}
	if err != nil {
		return "", err
	}
	_ = p.c.Settings.Set(p.c.Ctx, "tunnel:"+serverID, addr)
	return addr, nil
}

// PlayitAddress returns the stored tunnel address for a server, if any.
func (p *Playit) PlayitAddress(serverID string) string {
	v, _, _ := p.c.Settings.Get(p.c.Ctx, "tunnel:"+serverID)
	return v
}

func (p *Playit) PlayitStop() error { return p.c.RT.Playit.Stop() }
