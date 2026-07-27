package store

import (
	"context"
	"errors"
	"testing"

	"minego/internal/core"
)

func TestServerRepoRoundTrip(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewServerRepo(db)
	ctx := context.Background()

	s := core.Server{
		ID: "test-abc123", Name: "Test", Dir: `C:\data\servers\test`,
		Type: core.Vanilla, MCVersion: "1.21.1", MemoryMB: 2048,
		JavaPath: `C:\java\bin\java.exe`, JarName: "server.jar",
	}
	if err := repo.Save(ctx, s); err != nil {
		t.Fatal(err)
	}

	got, err := repo.Get(ctx, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != s.Name || got.MCVersion != s.MCVersion || got.MemoryMB != s.MemoryMB || got.Type != s.Type {
		t.Fatalf("round-trip mismatch: %+v", got)
	}
	if got.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set on save")
	}

	// Upsert: change a field, save again, expect one row updated.
	s.MemoryMB = 4096
	if err := repo.Save(ctx, s); err != nil {
		t.Fatal(err)
	}
	list, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("want 1 server after upsert, got %d", len(list))
	}
	if list[0].MemoryMB != 4096 {
		t.Errorf("upsert did not update memory: %d", list[0].MemoryMB)
	}

	if err := repo.Delete(ctx, s.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Get(ctx, s.ID); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("want ErrNotFound after delete, got %v", err)
	}
}

func TestSettingsRepo(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewSettingsRepo(db)
	ctx := context.Background()

	if _, ok, _ := repo.Get(ctx, "theme"); ok {
		t.Error("missing key should report ok=false")
	}
	if err := repo.Set(ctx, "theme", "dark"); err != nil {
		t.Fatal(err)
	}
	if err := repo.Set(ctx, "theme", "light"); err != nil { // overwrite
		t.Fatal(err)
	}
	v, ok, _ := repo.Get(ctx, "theme")
	if !ok || v != "light" {
		t.Errorf("got %q ok=%v, want light", v, ok)
	}
}
