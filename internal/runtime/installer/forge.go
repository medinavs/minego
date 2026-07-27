package installer

import (
	"context"
	"fmt"
	"net/http"

	"minego/internal/core"
)

// Forge installs Minecraft Forge by running the official installer jar with
// --installServer, then launches via the generated args file. Modern Forge
// (MC 1.17+) uses the args-file launch form; older Forge is not supported here.
type Forge struct{ http *http.Client }

func NewForge() *Forge { return &Forge{http: newHTTP()} }

func (f *Forge) Supports(t core.ServerType) bool { return t == core.Forge }

func (f *Forge) Install(ctx context.Context, spec core.InstallSpec) (core.InstallResult, error) {
	mc := spec.Server.MCVersion
	versions, err := mavenVersions(ctx, f.http, "https://maven.minecraftforge.net/net/minecraftforge/forge/maven-metadata.xml")
	if err != nil {
		return core.InstallResult{}, fmt.Errorf("forge versions: %w", err)
	}
	// Forge versions look like "1.21.1-52.1.16"; match the exact MC prefix.
	full := latestWithPrefix(versions, mc+"-")
	if full == "" {
		return core.InstallResult{}, fmt.Errorf("no forge build for MC %s", mc)
	}
	jarURL := fmt.Sprintf("https://maven.minecraftforge.net/net/minecraftforge/forge/%s/forge-%s-installer.jar", full, full)

	out, err := runInstallerJar(ctx, f.http, spec.Server.JavaPath, spec.Server.Dir, jarURL, "--installServer")
	if err != nil {
		return core.InstallResult{}, fmt.Errorf("%w\n%s", err, tail(out))
	}

	argsFile, err := findArgsFile(spec.Server.Dir)
	if err != nil {
		return core.InstallResult{}, err
	}
	if err := writeBaseFiles(spec.Server); err != nil {
		return core.InstallResult{}, err
	}
	return core.InstallResult{LaunchArgs: []string{"@" + argsFile, "nogui"}}, nil
}

// tail returns the last ~1KB of installer output for error messages.
func tail(s string) string {
	const n = 1024
	if len(s) > n {
		return "…" + s[len(s)-n:]
	}
	return s
}
