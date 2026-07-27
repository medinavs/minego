// Package files provides path-traversal-safe filesystem operations rooted at a
// server directory, plus server.properties parsing and world (zip) helpers.
// Every operation resolves paths against a base and refuses to escape it.
package files

import (
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// MaxReadBytes caps text-file reads exposed to the editor.
const MaxReadBytes = 8 << 20 // 8 MiB

var ErrUnsafePath = errors.New("path escapes server directory")

// Entry is one item in a directory listing.
type Entry struct {
	Name    string    `json:"name"`
	Path    string    `json:"path"` // relative to base, forward slashes
	IsDir   bool      `json:"isDir"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"modTime"`
}

// resolve joins base and a user-supplied relative path, guaranteeing the result
// stays within base.
func resolve(base, rel string) (string, error) {
	base = filepath.Clean(base)
	target := filepath.Clean(filepath.Join(base, filepath.FromSlash(rel)))
	if target != base && !strings.HasPrefix(target, base+string(os.PathSeparator)) {
		return "", ErrUnsafePath
	}
	return target, nil
}

// List returns the contents of base/rel, directories first then files by name.
func List(base, rel string) ([]Entry, error) {
	dir, err := resolve(base, rel)
	if err != nil {
		return nil, err
	}
	des, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(des))
	for _, de := range des {
		info, err := de.Info()
		if err != nil {
			continue
		}
		out = append(out, Entry{
			Name:    de.Name(),
			Path:    path.Join(rel, de.Name()),
			IsDir:   de.IsDir(),
			Size:    info.Size(),
			ModTime: info.ModTime(),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}

// Read returns the text content of base/rel (capped at MaxReadBytes).
func Read(base, rel string) (string, error) {
	p, err := resolve(base, rel)
	if err != nil {
		return "", err
	}
	fi, err := os.Stat(p)
	if err != nil {
		return "", err
	}
	if fi.Size() > MaxReadBytes {
		return "", errors.New("file too large to edit in-app")
	}
	b, err := os.ReadFile(p)
	return string(b), err
}

func Write(base, rel, content string) error {
	p, err := resolve(base, rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(content), 0o644)
}

func Mkdir(base, rel string) error {
	p, err := resolve(base, rel)
	if err != nil {
		return err
	}
	return os.MkdirAll(p, 0o755)
}

// Touch creates an empty file (error if it already exists).
func Touch(base, rel string) error {
	p, err := resolve(base, rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	return f.Close()
}

// Delete removes a file or directory tree.
func Delete(base, rel string) error {
	p, err := resolve(base, rel)
	if err != nil {
		return err
	}
	if p == filepath.Clean(base) {
		return errors.New("refusing to delete server root")
	}
	return os.RemoveAll(p)
}

// Rename changes the base name of base/rel (newName must be a plain name).
func Rename(base, rel, newName string) error {
	if strings.ContainsAny(newName, `/\`) || newName == "" || newName == "." || newName == ".." {
		return errors.New("invalid name")
	}
	src, err := resolve(base, rel)
	if err != nil {
		return err
	}
	dst := filepath.Join(filepath.Dir(src), newName)
	return os.Rename(src, dst)
}

// CopyInto copies an external file at srcAbs into base/relDir, keeping its name.
func CopyInto(base, relDir, srcAbs string) error {
	dstDir, err := resolve(base, relDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return err
	}
	return copyFile(srcAbs, filepath.Join(dstDir, filepath.Base(srcAbs)))
}

// CopyOut copies base/rel to an external absolute path.
func CopyOut(base, rel, dstAbs string) error {
	src, err := resolve(base, rel)
	if err != nil {
		return err
	}
	return copyFile(src, dstAbs)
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
