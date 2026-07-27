package installer

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"minego/internal/sysproc"
)

// mavenVersions fetches and returns all versions from a maven-metadata.xml.
func mavenVersions(ctx context.Context, hc *http.Client, metadataURL string) ([]string, error) {
	var md struct {
		Versioning struct {
			Versions struct {
				Version []string `xml:"version"`
			} `xml:"versions"`
		} `xml:"versioning"`
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, metadataURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", metadataURL, resp.Status)
	}
	if err := xml.NewDecoder(resp.Body).Decode(&md); err != nil {
		return nil, err
	}
	return md.Versioning.Versions.Version, nil
}

// latestWithPrefix returns the last version whose string starts with prefix.
// maven-metadata lists versions in ascending order, so last = newest.
func latestWithPrefix(versions []string, prefix string) string {
	var latest string
	for _, v := range versions {
		if strings.HasPrefix(v, prefix) {
			latest = v
		}
	}
	return latest
}

// runInstallerJar downloads an installer jar and runs it with the given Java in
// workDir. Its combined output is returned for diagnostics.
func runInstallerJar(ctx context.Context, hc *http.Client, javaPath, workDir, jarURL string, args ...string) (string, error) {
	tmp, err := os.CreateTemp("", "minego-installer-*.jar")
	if err != nil {
		return "", err
	}
	tmp.Close()
	defer os.Remove(tmp.Name())

	if err := fetch(ctx, hc, jarURL, tmp.Name(), "", nil); err != nil {
		return "", fmt.Errorf("download installer: %w", err)
	}
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return "", err
	}

	cmdArgs := append([]string{"-jar", tmp.Name()}, args...)
	cmd := exec.CommandContext(ctx, javaPath, cmdArgs...)
	cmd.Dir = workDir
	sysproc.Hide(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("installer jar failed: %w", err)
	}
	return string(out), nil
}

// SetupServerPack runs a server pack's bundled Forge/NeoForge installer jar
// (which the pack ships un-run) with the given Java in dir, then returns the
// launch args from the generated args file. installArg is "--installServer"
// (Forge) or "--install-server" (NeoForge).
func SetupServerPack(ctx context.Context, javaPath, dir, installerJar, installArg string) ([]string, error) {
	cmd := exec.CommandContext(ctx, javaPath, "-jar", installerJar, installArg)
	cmd.Dir = dir
	sysproc.Hide(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("run server-pack installer: %w\n%s", err, tail(string(out)))
	}
	argsFile, err := findArgsFile(dir)
	if err != nil {
		return nil, err
	}
	return []string{"@" + argsFile, "nogui"}, nil
}

// findArgsFile locates the platform launch args file a modern Forge/NeoForge
// install produces (win_args.txt / unix_args.txt), returned relative to dir.
func findArgsFile(dir string) (string, error) {
	want := "unix_args.txt"
	if runtime.GOOS == "windows" {
		want = "win_args.txt"
	}
	var rel string
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || rel != "" {
			return nil
		}
		if !d.IsDir() && d.Name() == want {
			r, e := filepath.Rel(dir, path)
			if e == nil {
				rel = filepath.ToSlash(r)
			}
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if rel == "" {
		return "", fmt.Errorf("%s not found after install", want)
	}
	return rel, nil
}
