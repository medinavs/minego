package java

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

// extractArchive must pick the format from magic bytes, not a URL suffix
// (GitHub's signed redirect drops the .zip/.tar.gz extension).
func TestExtractArchiveByMagic(t *testing.T) {
	// A zip holding bin/foo.txt.
	var zbuf bytes.Buffer
	zw := zip.NewWriter(&zbuf)
	w, _ := zw.Create("jdk/bin/foo.txt")
	w.Write([]byte("hi"))
	zw.Close()

	// A tar.gz holding bin/bar.txt.
	var tbuf bytes.Buffer
	gw := gzip.NewWriter(&tbuf)
	tw := tar.NewWriter(gw)
	body := []byte("yo")
	tw.WriteHeader(&tar.Header{Name: "jdk/bin/bar.txt", Mode: 0o644, Size: int64(len(body))})
	tw.Write(body)
	tw.Close()
	gw.Close()

	for _, tc := range []struct{ name, data, want string }{
		{"zip", zbuf.String(), "jdk/bin/foo.txt"},
		{"targz", tbuf.String(), "jdk/bin/bar.txt"},
	} {
		dest := t.TempDir()
		if err := extractArchive(bytes.NewReader([]byte(tc.data)), dest); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(tc.want))); err != nil {
			t.Errorf("%s: expected %s extracted: %v", tc.name, tc.want, err)
		}
	}

	if err := extractArchive(bytes.NewReader([]byte("<html>nope")), t.TempDir()); err == nil {
		t.Error("expected error on non-archive input")
	}
}

func TestSelectForMC(t *testing.T) {
	m := New(t.TempDir())
	cases := map[string]int{
		"1.8.9":    8,
		"1.12.2":   8,
		"1.16.5":   8,
		"1.17":     17,
		"1.17.1":   17,
		"1.18.2":   17,
		"1.20.1":   17,
		"1.20.4":   17,
		"1.20.5":   21,
		"1.20.6":   21,
		"1.21":     21,
		"1.21.4":   21,
		"1.21-pre1": 21, // pre-release suffix stripped
	}
	for in, want := range cases {
		if got := m.SelectForMC(in); got != want {
			t.Errorf("SelectForMC(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestMajorFromVersion(t *testing.T) {
	cases := map[string]int{
		"1.8.0_402": 8,
		"11.0.20":   11,
		"17.0.9":    17,
		"21":        21,
		"21.0.1+12": 21,
	}
	for in, want := range cases {
		if got := majorFromVersion(in); got != want {
			t.Errorf("majorFromVersion(%q) = %d, want %d", in, got, want)
		}
	}
}
