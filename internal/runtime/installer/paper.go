package installer

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"path/filepath"

	"minego/internal/core"
)

// Paper installs PaperMC via the fill.papermc.io v3 API. The Paper jar is
// self-contained: it downloads the vanilla server on first run, so we only need
// the latest stable Paper build for the target MC version.
type Paper struct {
	http    *http.Client
	project string // "paper"
	typ     core.ServerType
}

func NewPaper() *Paper {
	return &Paper{http: newHTTP(), project: "paper", typ: core.Paper}
}

func (p *Paper) Supports(t core.ServerType) bool { return t == p.typ }

func (p *Paper) Install(ctx context.Context, spec core.InstallSpec) (core.InstallResult, error) {
	mc := spec.Server.MCVersion
	url := fmt.Sprintf("https://fill.papermc.io/v3/projects/%s/versions/%s/builds/latest", p.project, mc)

	var build struct {
		Downloads map[string]struct {
			Name      string `json:"name"`
			URL       string `json:"url"`
			Checksums struct {
				SHA256 string `json:"sha256"`
			} `json:"checksums"`
		} `json:"downloads"`
	}
	if err := getJSON(ctx, p.http, url, &build); err != nil {
		return core.InstallResult{}, fmt.Errorf("paper latest build for %s: %w", mc, err)
	}
	dl, ok := build.Downloads["server:default"]
	if !ok || dl.URL == "" {
		return core.InstallResult{}, fmt.Errorf("no paper server download for MC %s", mc)
	}

	jar := filepath.Join(spec.Server.Dir, spec.Server.JarName)
	if err := fetch(ctx, p.http, dl.URL, jar, dl.Checksums.SHA256, sha256.New()); err != nil {
		return core.InstallResult{}, err
	}
	return core.InstallResult{}, writeBaseFiles(spec.Server)
}
