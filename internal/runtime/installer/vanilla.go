// Package installer contains server-software installers. Each server flavour
// is one Installer; the runtime picks the first that Supports the type.
package installer

import (
	"context"
	"crypto/sha1"
	"net/http"
	"path/filepath"

	"minego/internal/core"
)

// Vanilla installs a Mojang vanilla server from the resolved manifest download.
type Vanilla struct{ http *http.Client }

func NewVanilla() *Vanilla { return &Vanilla{http: newHTTP()} }

func (v *Vanilla) Supports(t core.ServerType) bool { return t == core.Vanilla }

func (v *Vanilla) Install(ctx context.Context, spec core.InstallSpec) (core.InstallResult, error) {
	jar := filepath.Join(spec.Server.Dir, spec.Server.JarName)
	if err := fetch(ctx, v.http, spec.Download.URL, jar, spec.Download.SHA1, sha1.New()); err != nil {
		return core.InstallResult{}, err
	}
	return core.InstallResult{}, writeBaseFiles(spec.Server)
}
