package installer

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"

	"minego/internal/core"
)

// Fabric installs the Fabric server launcher jar. That jar is self-bootstrapping:
// on first run it downloads the vanilla server and Fabric libraries itself, so we
// only fetch the launcher for the newest stable loader + installer.
type Fabric struct{ http *http.Client }

func NewFabric() *Fabric { return &Fabric{http: newHTTP()} }

func (f *Fabric) Supports(t core.ServerType) bool { return t == core.Fabric }

func (f *Fabric) Install(ctx context.Context, spec core.InstallSpec) (core.InstallResult, error) {
	mc := spec.Server.MCVersion

	loader, err := f.latestStable(ctx, "https://meta.fabricmc.net/v2/versions/loader")
	if err != nil {
		return core.InstallResult{}, fmt.Errorf("fabric loader: %w", err)
	}
	installer, err := f.latestStable(ctx, "https://meta.fabricmc.net/v2/versions/installer")
	if err != nil {
		return core.InstallResult{}, fmt.Errorf("fabric installer: %w", err)
	}

	// This endpoint returns a ready-to-run server launcher jar.
	url := fmt.Sprintf("https://meta.fabricmc.net/v2/versions/loader/%s/%s/%s/server/jar", mc, loader, installer)
	jar := filepath.Join(spec.Server.Dir, spec.Server.JarName)
	// ponytail: no digest published for this endpoint; HTTPS only.
	if err := fetch(ctx, f.http, url, jar, "", nil); err != nil {
		return core.InstallResult{}, err
	}
	return core.InstallResult{}, writeBaseFiles(spec.Server)
}

// latestStable returns the first entry marked stable from a Fabric meta list.
func (f *Fabric) latestStable(ctx context.Context, url string) (string, error) {
	var list []struct {
		Version string `json:"version"`
		Stable  bool   `json:"stable"`
	}
	if err := getJSON(ctx, f.http, url, &list); err != nil {
		return "", err
	}
	for _, e := range list {
		if e.Stable {
			return e.Version, nil
		}
	}
	if len(list) > 0 {
		return list[0].Version, nil // fall back to newest
	}
	return "", fmt.Errorf("empty version list from %s", url)
}
