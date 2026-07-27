package provider

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// safeJoin is the trust boundary for manifest-supplied paths (.mrpack/CF).
func TestSafeJoinRejectsTraversal(t *testing.T) {
	base := t.TempDir()
	for _, bad := range []string{"../evil", "../../etc/passwd", "a/../../evil"} {
		if _, err := safeJoin(base, bad); err == nil {
			t.Errorf("safeJoin allowed traversal path %q", bad)
		}
	}
	got, err := safeJoin(base, "mods/sodium.jar")
	if err != nil {
		t.Fatalf("safeJoin rejected valid path: %v", err)
	}
	if !strings.HasPrefix(got, filepath.Clean(base)+string(os.PathSeparator)) {
		t.Errorf("safeJoin returned path outside base: %s", got)
	}
}

func TestIsServerBreaker(t *testing.T) {
	breakers := []string{"mods/e4mc-fabric-6.2.0-modern.jar", "e4mc.jar", "World-Host-1.2.jar", "oculus-mc1.20.1-1.8.0.jar", "embeddium-0.3.31.jar", "colorwheel-forge-1.1.1.jar"}
	for _, p := range breakers {
		if !IsServerBreaker(p) {
			t.Errorf("expected %q to be flagged as a server breaker", p)
		}
	}
	for _, ok := range []string{"config/iris.txt", "fabric-api.jar", "jei-1.20.1.jar", "create-6.0.0.jar"} {
		if IsServerBreaker(ok) {
			t.Errorf("did not expect %q to be flagged", ok)
		}
	}
}
