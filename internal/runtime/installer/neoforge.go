package installer

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"minego/internal/core"
)

// NeoForge installs NeoForge via its installer jar (--install-server), launching
// through the generated args file (same form as modern Forge).
type NeoForge struct{ http *http.Client }

func NewNeoForge() *NeoForge { return &NeoForge{http: newHTTP()} }

func (n *NeoForge) Supports(t core.ServerType) bool { return t == core.NeoForge }

func (n *NeoForge) Install(ctx context.Context, spec core.InstallSpec) (core.InstallResult, error) {
	mc := spec.Server.MCVersion
	prefix, err := neoforgePrefix(mc)
	if err != nil {
		return core.InstallResult{}, err
	}
	versions, err := mavenVersions(ctx, n.http, "https://maven.neoforged.net/releases/net/neoforged/neoforge/maven-metadata.xml")
	if err != nil {
		return core.InstallResult{}, fmt.Errorf("neoforge versions: %w", err)
	}
	// NeoForge versions look like "21.1.243" for MC 1.21.1.
	full := latestWithPrefix(versions, prefix)
	if full == "" {
		return core.InstallResult{}, fmt.Errorf("no neoforge build for MC %s (prefix %s)", mc, prefix)
	}
	jarURL := fmt.Sprintf("https://maven.neoforged.net/releases/net/neoforged/neoforge/%s/neoforge-%s-installer.jar", full, full)

	out, err := runInstallerJar(ctx, n.http, spec.Server.JavaPath, spec.Server.Dir, jarURL, "--install-server")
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

// neoforgePrefix maps a Minecraft version to the NeoForge version prefix:
// MC 1.X.Y -> "X.Y."  and MC 1.X -> "X.0.".
func neoforgePrefix(mc string) (string, error) {
	parts := strings.Split(strings.SplitN(mc, "-", 2)[0], ".")
	if len(parts) < 2 || parts[0] != "1" {
		return "", fmt.Errorf("neoforge only supports MC 1.20.2+ (got %q)", mc)
	}
	minor := parts[1]
	patch := "0"
	if len(parts) > 2 {
		patch = parts[2]
	}
	if _, err := strconv.Atoi(minor); err != nil {
		return "", fmt.Errorf("bad MC version %q", mc)
	}
	return minor + "." + patch + ".", nil
}
