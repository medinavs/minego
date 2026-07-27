// Package backup creates and restores zip snapshots of a server directory.
package backup

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"minego/internal/core"
	"minego/internal/runtime/files"
)

// Manager stores backups under <root>/backups/<serverID>/<timestamp>.zip.
type Manager struct{ root string }

func New(root string) *Manager { return &Manager{root: root} }

// Info describes one stored backup.
type Info struct {
	Name string    `json:"name"`
	Size int64     `json:"size"`
	Time time.Time `json:"time"`
}

func (m *Manager) dir(serverID string) string {
	return filepath.Join(m.root, "backups", serverID)
}

// Create zips the server's directory into a timestamped backup.
// ponytail: zips a live directory as-is; for a crash-consistent world, stop the
// server first (the app does this for manual backups).
func (m *Manager) Create(s core.Server) (Info, error) {
	dir := m.dir(s.ID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Info{}, err
	}
	name := time.Now().Format("2006-01-02_150405") + ".zip"
	dst := filepath.Join(dir, name)
	if err := files.ZipDir(s.Dir, dst); err != nil {
		os.Remove(dst)
		return Info{}, err
	}
	fi, err := os.Stat(dst)
	if err != nil {
		return Info{}, err
	}
	return Info{Name: name, Size: fi.Size(), Time: fi.ModTime()}, nil
}

// List returns backups for a server, newest first.
func (m *Manager) List(serverID string) ([]Info, error) {
	des, err := os.ReadDir(m.dir(serverID))
	if err != nil {
		if os.IsNotExist(err) {
			return []Info{}, nil
		}
		return nil, err
	}
	var out []Info
	for _, de := range des {
		if de.IsDir() || !strings.HasSuffix(de.Name(), ".zip") {
			continue
		}
		fi, err := de.Info()
		if err != nil {
			continue
		}
		out = append(out, Info{Name: de.Name(), Size: fi.Size(), Time: fi.ModTime()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time.After(out[j].Time) })
	return out, nil
}

// Restore replaces the server directory contents with a backup. The caller must
// stop the server first.
func (m *Manager) Restore(s core.Server, name string) error {
	if err := safeName(name); err != nil {
		return err
	}
	src := filepath.Join(m.dir(s.ID), name)
	if _, err := os.Stat(src); err != nil {
		return fmt.Errorf("backup not found: %w", err)
	}
	// Clear existing contents (but keep the dir) then extract.
	if err := clearDir(s.Dir); err != nil {
		return err
	}
	return files.Unzip(src, s.Dir)
}

func (m *Manager) Delete(serverID, name string) error {
	if err := safeName(name); err != nil {
		return err
	}
	return os.Remove(filepath.Join(m.dir(serverID), name))
}

// Prune deletes oldest backups beyond keep (keep <= 0 disables pruning).
func (m *Manager) Prune(serverID string, keep int) error {
	if keep <= 0 {
		return nil
	}
	list, err := m.List(serverID)
	if err != nil {
		return err
	}
	for _, b := range list[min(keep, len(list)):] {
		if err := m.Delete(serverID, b.Name); err != nil {
			return err
		}
	}
	return nil
}

func safeName(name string) error {
	if name == "" || strings.ContainsAny(name, `/\`) || !strings.HasSuffix(name, ".zip") {
		return fmt.Errorf("invalid backup name %q", name)
	}
	return nil
}

func clearDir(dir string) error {
	des, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, de := range des {
		if err := os.RemoveAll(filepath.Join(dir, de.Name())); err != nil {
			return err
		}
	}
	return nil
}
