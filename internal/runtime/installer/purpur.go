package installer

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"

	"minego/internal/core"
)

// Purpur installs PurpurMC (a Paper fork). Its API exposes a latest build per
// MC version and a direct download endpoint.
type Purpur struct{ http *http.Client }

func NewPurpur() *Purpur { return &Purpur{http: newHTTP()} }

func (p *Purpur) Supports(t core.ServerType) bool { return t == core.Purpur }

func (p *Purpur) Install(ctx context.Context, spec core.InstallSpec) (core.InstallResult, error) {
	mc := spec.Server.MCVersion
	var meta struct {
		Builds struct {
			Latest string `json:"latest"`
		} `json:"builds"`
	}
	if err := getJSON(ctx, p.http, "https://api.purpurmc.org/v2/purpur/"+mc, &meta); err != nil {
		return core.InstallResult{}, fmt.Errorf("purpur meta for %s: %w", mc, err)
	}
	if meta.Builds.Latest == "" {
		return core.InstallResult{}, fmt.Errorf("no purpur build for MC %s", mc)
	}
	// ponytail: skip hash verify — Purpur's md5 needs an extra request; the
	// download is over HTTPS. Add build-detail md5 check if integrity matters.
	url := fmt.Sprintf("https://api.purpurmc.org/v2/purpur/%s/%s/download", mc, meta.Builds.Latest)
	jar := filepath.Join(spec.Server.Dir, spec.Server.JarName)
	if err := fetch(ctx, p.http, url, jar, "", nil); err != nil {
		return core.InstallResult{}, err
	}
	return core.InstallResult{}, writeBaseFiles(spec.Server)
}
