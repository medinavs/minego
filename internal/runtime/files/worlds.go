package files

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// worldSuffixes are the sibling dimension folders vanilla creates alongside a
// world (Paper/Spigot split dimensions into these).
var worldSuffixes = []string{"", "_nether", "_the_end"}

// ListWorlds returns directory names in base that contain a level.dat.
func ListWorlds(base string) ([]string, error) {
	des, err := os.ReadDir(base)
	if err != nil {
		return nil, err
	}
	var worlds []string
	for _, de := range des {
		if !de.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(base, de.Name(), "level.dat")); err == nil {
			worlds = append(worlds, de.Name())
		}
	}
	return worlds, nil
}

// DeleteWorld removes a world and its dimension folders.
func DeleteWorld(base, name string) error {
	if err := checkWorldName(name); err != nil {
		return err
	}
	for _, suf := range worldSuffixes {
		p, err := resolve(base, name+suf)
		if err != nil {
			return err
		}
		if err := os.RemoveAll(p); err != nil {
			return err
		}
	}
	return nil
}

// ResetWorld deletes the world so the server regenerates it on next start.
func ResetWorld(base, name string) error { return DeleteWorld(base, name) }

// DuplicateWorld copies a world tree (main dimension only) to newName.
func DuplicateWorld(base, name, newName string) error {
	if err := checkWorldName(name); err != nil {
		return err
	}
	if err := checkWorldName(newName); err != nil {
		return err
	}
	src, err := resolve(base, name)
	if err != nil {
		return err
	}
	dst, err := resolve(base, newName)
	if err != nil {
		return err
	}
	if _, err := os.Stat(dst); err == nil {
		return fmt.Errorf("world %q already exists", newName)
	}
	return copyTree(src, dst)
}

// ExportWorld zips a world directory to dstZip (an external path).
func ExportWorld(base, name, dstZip string) error {
	if err := checkWorldName(name); err != nil {
		return err
	}
	src, err := resolve(base, name)
	if err != nil {
		return err
	}
	return ZipDir(src, dstZip)
}

// ImportWorld extracts srcZip into base as a world directory named after the zip
// (or its top-level folder).
func ImportWorld(base, srcZip string) error {
	name := strings.TrimSuffix(filepath.Base(srcZip), filepath.Ext(srcZip))
	if err := checkWorldName(name); err != nil {
		return err
	}
	dst, err := resolve(base, name)
	if err != nil {
		return err
	}
	return Unzip(srcZip, dst)
}

func checkWorldName(name string) error {
	if name == "" || strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return fmt.Errorf("invalid world name %q", name)
	}
	return nil
}

// CopyDir recursively copies src into dst (used for importing a server folder).
func CopyDir(src, dst string) error { return copyTree(src, dst) }

func copyTree(src, dst string) error {
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(p, target)
	})
}

// ZipDir writes all of srcDir into a new zip at dstZip.
func ZipDir(srcDir, dstZip string) error {
	f, err := os.Create(dstZip)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	defer zw.Close()
	return filepath.Walk(srcDir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(srcDir, p)
		w, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		_, err = io.Copy(w, in)
		return err
	})
}

// Unzip extracts srcZip into destDir, guarding against zip-slip.
func Unzip(srcZip, destDir string) error {
	zr, err := zip.OpenReader(srcZip)
	if err != nil {
		return err
	}
	defer zr.Close()
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	dest := filepath.Clean(destDir)
	for _, zf := range zr.File {
		target := filepath.Join(dest, zf.Name)
		if target != dest && !strings.HasPrefix(target, dest+string(os.PathSeparator)) {
			return fmt.Errorf("unsafe zip entry: %s", zf.Name)
		}
		if zf.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := zf.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		out.Close()
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
