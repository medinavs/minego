package importer

import (
	"os"
	"path/filepath"
	"testing"

	"minego/internal/core"
)

func write(t *testing.T, dir, rel string) {
	p := filepath.Join(dir, rel)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDetect(t *testing.T) {
	t.Run("paper with version", func(t *testing.T) {
		d := t.TempDir()
		write(t, d, "paper-1.21.1-133.jar")
		got := Detect(d)
		if got.Type != core.Paper || got.MCVersion != "1.21.1" || got.JarName != "paper-1.21.1-133.jar" {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("fabric", func(t *testing.T) {
		d := t.TempDir()
		write(t, d, "fabric-server-launch.jar")
		got := Detect(d)
		if got.Type != core.Fabric || got.JarName != "fabric-server-launch.jar" {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("vanilla fallback", func(t *testing.T) {
		d := t.TempDir()
		write(t, d, "server.jar")
		got := Detect(d)
		if got.Type != core.Vanilla || got.JarName != "server.jar" {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("forge server pack (un-run installer)", func(t *testing.T) {
		d := t.TempDir()
		write(t, d, "forge-1.20.1-47.4.0-installer.jar")
		write(t, d, "run.bat")
		write(t, d, "user_jvm_args.txt")
		got := Detect(d)
		if got.Type != core.Forge || got.InstallerJar != "forge-1.20.1-47.4.0-installer.jar" || got.MCVersion != "1.20.1" {
			t.Errorf("got %+v", got)
		}
	})
	t.Run("neoforge args", func(t *testing.T) {
		d := t.TempDir()
		suffix := "unix_args.txt"
		if os.PathSeparator == '\\' {
			suffix = "win_args.txt"
		}
		write(t, d, filepath.Join("libraries", "net", "neoforged", "neoforge", "21.1.5", suffix))
		got := Detect(d)
		if got.Type != core.NeoForge || len(got.LaunchArgs) == 0 || got.MCVersion != "21.1.5" {
			t.Errorf("got %+v", got)
		}
	})
}
