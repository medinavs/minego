package backup

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"minego/internal/core"
)

func TestBackupCreateListRestorePrune(t *testing.T) {
	root := t.TempDir()
	srvDir := filepath.Join(root, "servers", "s1")
	os.MkdirAll(srvDir, 0o755)
	os.WriteFile(filepath.Join(srvDir, "server.properties"), []byte("motd=hi\n"), 0o644)

	m := New(root)
	s := core.Server{ID: "s1", Dir: srvDir}

	// Create three backups (distinct timestamps).
	for i := 0; i < 3; i++ {
		if _, err := m.Create(s); err != nil {
			t.Fatal(err)
		}
		time.Sleep(1100 * time.Millisecond) // filename has second resolution
	}
	list, err := m.List("s1")
	if err != nil || len(list) != 3 {
		t.Fatalf("List = %d backups, %v; want 3", len(list), err)
	}
	if !list[0].Time.After(list[1].Time) {
		t.Error("backups should be newest-first")
	}

	// Restore: wipe the dir then restore latest, expect the file back.
	os.Remove(filepath.Join(srvDir, "server.properties"))
	if err := m.Restore(s, list[0].Name); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(srvDir, "server.properties")); err != nil {
		t.Errorf("restore did not recreate file: %v", err)
	}

	// Prune to 1 → two oldest deleted.
	if err := m.Prune("s1", 1); err != nil {
		t.Fatal(err)
	}
	if list, _ := m.List("s1"); len(list) != 1 {
		t.Errorf("after prune want 1 backup, got %d", len(list))
	}
}
