package provider

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// safeJoin joins base and a manifest-supplied relative path, rejecting any that
// would escape base (zip-slip / manifest-path traversal).
func safeJoin(base, rel string) (string, error) {
	base = filepath.Clean(base)
	target := filepath.Clean(filepath.Join(base, filepath.FromSlash(rel)))
	if target != base && !strings.HasPrefix(target, base+string(os.PathSeparator)) {
		return "", fmt.Errorf("unsafe modpack path: %s", rel)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", err
	}
	return target, nil
}

// serverBreakers are always-client mods that crash a dedicated server but that
// env metadata can't be trusted to exclude — and CurseForge modpack manifests
// carry no client/server flags at all, so every listed file is installed unless
// filtered here. Covers "share your world" mods and client renderers/shaders.
// ponytail: filename denylist; extend only when a mod is confirmed to break servers.
var serverBreakers = []string{
	"e4mc", "world-host", "worldhost", // client LAN-share mods
	"oculus", "iris", // shaders (Forge/Fabric) — reference client-only classes
	"embeddium", "rubidium", "sodium", // client renderers (+ sodium* addons)
	"colorwheel", // client rendering library
}

// IsServerBreaker reports whether a modpack file is a known client-only mod that
// crashes dedicated servers, so it can be skipped on a server install.
func IsServerBreaker(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	if !strings.HasSuffix(base, ".jar") {
		return false // only skip mod jars, never config/override files
	}
	for _, b := range serverBreakers {
		if strings.Contains(base, b) {
			return true
		}
	}
	return false
}

// copyOverrides merges the contents of an overrides directory into destDir,
// skipping known server-breaking client mods.
// Missing source dirs are ignored.
func copyOverrides(srcDir, destDir string) error {
	if _, err := os.Stat(srcDir); err != nil {
		return nil // no such overrides folder
	}
	return filepath.Walk(srcDir, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(srcDir, p)
		target := filepath.Join(destDir, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if IsServerBreaker(p) {
			return nil
		}
		return copyFileTo(p, target)
	})
}

func copyFileTo(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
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
