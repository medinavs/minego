package installer

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"minego/internal/core"
	"minego/internal/sysproc"
)

const buildToolsURL = "https://hub.spigotmc.org/jenkins/job/BuildTools/lastSuccessfulBuild/artifact/target/BuildTools.jar"

// Spigot builds the Spigot server locally with BuildTools. Spigot has no
// prebuilt distribution, so this needs a JDK (for javac) and git on PATH.
//
// ponytail: requires system JDK + git; no auto-install of those. The upgrade is
// a bundled JDK + portable git. In practice Paper is a drop-in Spigot superset,
// which is why the missing-toolchain error points users there.
type Spigot struct{ http *http.Client }

func NewSpigot() *Spigot { return &Spigot{http: newHTTP()} }

func (s *Spigot) Supports(t core.ServerType) bool { return t == core.Spigot }

func (s *Spigot) Install(ctx context.Context, spec core.InstallSpec) (core.InstallResult, error) {
	javac, err := exec.LookPath("javac")
	if err != nil {
		return core.InstallResult{}, fmt.Errorf(
			"Spigot needs a JDK (javac) installed to build with BuildTools. " +
				"Paper is a drop-in Spigot superset with prebuilt downloads — use Paper instead")
	}
	if _, err := exec.LookPath("git"); err != nil {
		return core.InstallResult{}, fmt.Errorf(
			"Spigot's BuildTools needs git installed. Install git, or use Paper instead")
	}

	mc := spec.Server.MCVersion
	buildDir := filepath.Join(spec.Server.Dir, ".buildtools")
	if err := os.MkdirAll(buildDir, 0o755); err != nil {
		return core.InstallResult{}, err
	}
	bt := filepath.Join(buildDir, "BuildTools.jar")
	if err := fetch(ctx, s.http, buildToolsURL, bt, "", nil); err != nil {
		return core.InstallResult{}, fmt.Errorf("download BuildTools: %w", err)
	}

	// Use the JDK's own java to run BuildTools (compiles Spigot — takes minutes).
	jdkJava := filepath.Join(filepath.Dir(javac), "java")
	if runtime.GOOS == "windows" {
		jdkJava += ".exe"
	}
	cmd := exec.CommandContext(ctx, jdkJava, "-jar", "BuildTools.jar", "--rev", mc)
	cmd.Dir = buildDir
	sysproc.Hide(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		return core.InstallResult{}, fmt.Errorf("BuildTools failed: %w\n%s", err, tail(string(out)))
	}

	built := filepath.Join(buildDir, "spigot-"+mc+".jar")
	dst := filepath.Join(spec.Server.Dir, spec.Server.JarName)
	if err := copyFile(built, dst); err != nil {
		return core.InstallResult{}, fmt.Errorf("locate built spigot jar: %w", err)
	}
	return core.InstallResult{}, writeBaseFiles(spec.Server)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
