// Package importer inspects an existing Minecraft server folder and guesses its
// software type, launch jar/args, and Minecraft version so it can be adopted.
package importer

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"minego/internal/core"
)

// Detected is the best-effort result of inspecting a server folder.
type Detected struct {
	Type      core.ServerType
	MCVersion string // "" if it couldn't be determined
	JarName   string
	// LaunchArgs is set for Forge/NeoForge args-file launches (already installed).
	LaunchArgs []string
	// InstallerJar is set when the folder is a Forge/NeoForge server pack whose
	// bundled installer has not been run yet; the caller must run it to produce
	// the launch args before the server can start.
	InstallerJar string
}

var versionRe = regexp.MustCompile(`(\d+\.\d+(?:\.\d+)?)`)

// Detect inspects dir. It never errors — an unrecognized folder is treated as a
// vanilla server.jar and the user can correct type/version in the UI.
func Detect(dir string) Detected {
	names := topLevelNames(dir)

	// Forge / NeoForge: args files under libraries/.
	if rel, ok := findArgsFile(filepath.Join(dir, "libraries", "net", "minecraftforge")); ok {
		return Detected{Type: core.Forge, JarName: "", LaunchArgs: []string{"@" + rel, "nogui"}, MCVersion: mcFromPath(rel)}
	}
	if rel, ok := findArgsFile(filepath.Join(dir, "libraries", "net", "neoforged")); ok {
		return Detected{Type: core.NeoForge, JarName: "", LaunchArgs: []string{"@" + rel, "nogui"}, MCVersion: mcFromPath(rel)}
	}

	// Loader launch jars.
	if has(names, "quilt-server-launch.jar") {
		return Detected{Type: core.Quilt, JarName: "quilt-server-launch.jar", LaunchArgs: []string{"-jar", "quilt-server-launch.jar", "nogui"}}
	}
	if has(names, "fabric-server-launch.jar") {
		return Detected{Type: core.Fabric, JarName: "fabric-server-launch.jar", LaunchArgs: []string{"-jar", "fabric-server-launch.jar", "nogui"}}
	}

	// Forge/NeoForge server pack: ships an un-run installer jar (+ run.bat,
	// user_jvm_args.txt) rather than the generated libraries/args files.
	for _, n := range names {
		low := strings.ToLower(n)
		if !strings.HasSuffix(low, ".jar") || !strings.Contains(low, "installer") {
			continue
		}
		if strings.Contains(low, "neoforge") {
			return Detected{Type: core.NeoForge, InstallerJar: n, MCVersion: versionRe.FindString(n)}
		}
		if strings.Contains(low, "forge") {
			return Detected{Type: core.Forge, InstallerJar: n, MCVersion: versionRe.FindString(n)}
		}
	}

	// Flavour jars by name prefix (they encode the MC version).
	for _, n := range names {
		low := strings.ToLower(n)
		if !strings.HasSuffix(low, ".jar") {
			continue
		}
		switch {
		case strings.HasPrefix(low, "paper"):
			return Detected{Type: core.Paper, JarName: n, MCVersion: versionRe.FindString(n)}
		case strings.HasPrefix(low, "purpur"):
			return Detected{Type: core.Purpur, JarName: n, MCVersion: versionRe.FindString(n)}
		case strings.HasPrefix(low, "spigot"):
			return Detected{Type: core.Spigot, JarName: n, MCVersion: versionRe.FindString(n)}
		}
	}

	// Fallback: vanilla.
	jar := "server.jar"
	if !has(names, jar) {
		for _, n := range names {
			if strings.HasSuffix(strings.ToLower(n), ".jar") {
				jar = n
				break
			}
		}
	}
	return Detected{Type: core.Vanilla, JarName: jar, MCVersion: mcFromProperties(dir)}
}

func topLevelNames(dir string) []string {
	des, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(des))
	for _, de := range des {
		out = append(out, de.Name())
	}
	return out
}

func has(names []string, target string) bool {
	for _, n := range names {
		if n == target {
			return true
		}
	}
	return false
}

// findArgsFile finds win_args.txt/unix_args.txt under root, returning its path
// relative to root's grandparent (the server dir) with forward slashes.
func findArgsFile(root string) (string, bool) {
	want := "unix_args.txt"
	if os.PathSeparator == '\\' {
		want = "win_args.txt"
	}
	// server dir is two levels up from net/<vendor>
	serverDir := filepath.Dir(filepath.Dir(filepath.Dir(root))) // .../libraries/net/x -> server dir
	var rel string
	filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || rel != "" {
			return nil
		}
		if !d.IsDir() && d.Name() == want {
			if r, e := filepath.Rel(serverDir, p); e == nil {
				rel = filepath.ToSlash(r)
			}
		}
		return nil
	})
	return rel, rel != ""
}

func mcFromPath(p string) string { return versionRe.FindString(p) }

func mcFromProperties(dir string) string {
	// server.properties has no version, but some servers keep a version file.
	b, err := os.ReadFile(filepath.Join(dir, "version_history.json"))
	if err != nil {
		return ""
	}
	return versionRe.FindString(string(b))
}
