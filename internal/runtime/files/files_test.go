package files

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveTraversal(t *testing.T) {
	base := filepath.Clean(t.TempDir())
	ok := []string{"", "a", "a/b/c", "./x", "server.properties"}
	for _, rel := range ok {
		if _, err := resolve(base, rel); err != nil {
			t.Errorf("resolve(%q) unexpected error: %v", rel, err)
		}
	}
	bad := []string{"..", "../x", "a/../../x", "../../etc/passwd"}
	for _, rel := range bad {
		if _, err := resolve(base, rel); err == nil {
			t.Errorf("resolve(%q) should have been rejected", rel)
		}
	}
}

func TestWriteReadDelete(t *testing.T) {
	base := t.TempDir()
	if err := Write(base, "cfg/test.txt", "hello"); err != nil {
		t.Fatal(err)
	}
	got, err := Read(base, "cfg/test.txt")
	if err != nil || got != "hello" {
		t.Fatalf("Read = %q, %v", got, err)
	}
	if err := Delete(base, "cfg"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(base, "cfg")); !os.IsNotExist(err) {
		t.Error("cfg should be gone")
	}
}

func TestPropertiesRoundTripAndValidation(t *testing.T) {
	base := t.TempDir()
	os.WriteFile(filepath.Join(base, "server.properties"),
		[]byte("# comment\nmotd=Hi\nmax-players=20\npvp=true\n"), 0o644)

	props, err := ReadProperties(base)
	if err != nil {
		t.Fatal(err)
	}
	if len(props) != 3 {
		t.Fatalf("want 3 props, got %d", len(props))
	}

	if err := WriteProperties(base, props); err != nil {
		t.Fatalf("valid props rejected: %v", err)
	}
	// bad int
	if err := WriteProperties(base, []Prop{{Key: "max-players", Value: "lots"}}); err == nil {
		t.Error("non-numeric max-players should fail")
	}
	// bad enum
	if err := WriteProperties(base, []Prop{{Key: "difficulty", Value: "extreme"}}); err == nil {
		t.Error("invalid difficulty should fail")
	}
	// unknown key accepted
	if err := WriteProperties(base, []Prop{{Key: "custom-thing", Value: "whatever"}}); err != nil {
		t.Errorf("unknown key should be accepted: %v", err)
	}
}
