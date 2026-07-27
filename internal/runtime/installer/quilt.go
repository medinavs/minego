package installer

import (
	"context"
	"fmt"
	"net/http"

	"minego/internal/core"
)

// Quilt installs the Quilt loader by running its installer jar, which produces a
// quilt-server-launch.jar launched with -jar.
type Quilt struct{ http *http.Client }

func NewQuilt() *Quilt { return &Quilt{http: newHTTP()} }

func (q *Quilt) Supports(t core.ServerType) bool { return t == core.Quilt }

const quiltLaunchJar = "quilt-server-launch.jar"

func (q *Quilt) Install(ctx context.Context, spec core.InstallSpec) (core.InstallResult, error) {
	mc := spec.Server.MCVersion
	versions, err := mavenVersions(ctx, q.http, "https://maven.quiltmc.org/repository/release/org/quiltmc/quilt-installer/maven-metadata.xml")
	if err != nil {
		return core.InstallResult{}, fmt.Errorf("quilt installer versions: %w", err)
	}
	if len(versions) == 0 {
		return core.InstallResult{}, fmt.Errorf("no quilt installer versions")
	}
	iv := versions[len(versions)-1] // newest
	jarURL := fmt.Sprintf("https://maven.quiltmc.org/repository/release/org/quiltmc/quilt-installer/%s/quilt-installer-%s.jar", iv, iv)

	// Downloads the vanilla server too, and writes quilt-server-launch.jar.
	out, err := runInstallerJar(ctx, q.http, spec.Server.JavaPath, spec.Server.Dir, jarURL,
		"install", "server", mc, "--download-server", "--install-dir=.")
	if err != nil {
		return core.InstallResult{}, fmt.Errorf("%w\n%s", err, tail(out))
	}
	if err := writeBaseFiles(spec.Server); err != nil {
		return core.InstallResult{}, err
	}
	return core.InstallResult{LaunchArgs: []string{"-jar", quiltLaunchJar, "nogui"}}, nil
}
