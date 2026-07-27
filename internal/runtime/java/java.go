// Package java implements core.JavaManager: detect system Java, auto-install
// a Temurin (Adoptium) JRE when a required major is missing, and pick the
// right major for a Minecraft version.
package java

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"minego/internal/core"
	"minego/internal/progress"
	"minego/internal/sysproc"
)

// Manager detects and installs Java runtimes under root/java.
type Manager struct {
	root string // application data root; managed JREs live in root/java/<major>
	http *http.Client
}

func New(root string) *Manager {
	return &Manager{root: root, http: &http.Client{Timeout: 10 * time.Minute}}
}

func exeName() string {
	if runtime.GOOS == "windows" {
		return "java.exe"
	}
	return "java"
}

// Detect returns all usable Java installs: PATH, JAVA_HOME, and managed ones.
func (m *Manager) Detect(ctx context.Context) ([]core.JavaInstall, error) {
	seen := map[string]bool{}
	var out []core.JavaInstall

	add := func(path, source string) {
		if path == "" {
			return
		}
		abs, err := filepath.Abs(path)
		if err != nil || seen[abs] {
			return
		}
		if _, err := os.Stat(abs); err != nil {
			return
		}
		major, ver := probe(ctx, abs)
		if major == 0 {
			return
		}
		seen[abs] = true
		out = append(out, core.JavaInstall{Path: abs, Major: major, Version: ver, Source: source})
	}

	if p, err := exec.LookPath(exeName()); err == nil {
		add(p, "system")
	}
	if jh := os.Getenv("JAVA_HOME"); jh != "" {
		add(filepath.Join(jh, "bin", exeName()), "system")
	}
	// Managed installs.
	entries, _ := os.ReadDir(filepath.Join(m.root, "java"))
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if p := findJava(filepath.Join(m.root, "java", e.Name())); p != "" {
			add(p, "managed")
		}
	}
	return out, nil
}

// Ensure returns a Java install of the given major, downloading one if needed.
func (m *Manager) Ensure(ctx context.Context, major int) (core.JavaInstall, error) {
	installs, _ := m.Detect(ctx)
	for _, ji := range installs {
		if ji.Major == major {
			return ji, nil
		}
	}
	return m.install(ctx, major)
}

var verRe = regexp.MustCompile(`version "([^"]+)"`)

// probe runs `java -version` (which prints to stderr) and parses the major.
func probe(ctx context.Context, javaPath string) (major int, version string) {
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, javaPath, "-version")
	sysproc.Hide(cmd)
	out, _ := cmd.CombinedOutput()
	mm := verRe.FindStringSubmatch(string(out))
	if len(mm) < 2 {
		return 0, ""
	}
	version = mm[1]
	return majorFromVersion(version), version
}

// majorFromVersion parses "1.8.0_402" -> 8 and "21.0.1" -> 21.
func majorFromVersion(v string) int {
	parts := strings.FieldsFunc(v, func(r rune) bool { return r == '.' || r == '_' || r == '+' || r == '-' })
	if len(parts) == 0 {
		return 0
	}
	first, _ := strconv.Atoi(parts[0])
	if first == 1 && len(parts) > 1 {
		second, _ := strconv.Atoi(parts[1])
		return second
	}
	return first
}

// SelectForMC is the fallback Java-major heuristic used when Mojang metadata
// omits the requirement (older versions). Prefer ServerDownload.JavaMajor from
// version metadata; this only fires when that is 0.
func (m *Manager) SelectForMC(mcVersion string) int {
	maj, enc := parseMC(mcVersion) // enc = minor*100+patch, e.g. 1.20.5 -> 2005
	switch {
	case maj > 1: // future major line
		return 21
	case enc >= 2005: // 1.20.5+ and 1.21+
		return 21
	case enc >= 1700: // 1.17 .. 1.20.4
		return 17
	default: // 1.16.5 and older
		return 8
	}
}

// parseMC turns "1.20.4" into (major=1, enc=2004): enc = minor*100 + patch.
func parseMC(v string) (major, enc int) {
	v = strings.FieldsFunc(v, func(r rune) bool { return r == '-' || r == ' ' })[0]
	parts := strings.Split(v, ".")
	atoi := func(s string) int { n, _ := strconv.Atoi(s); return n }
	if len(parts) == 0 {
		return 1, 0
	}
	major = atoi(parts[0])
	minor, patch := 0, 0
	if len(parts) > 1 {
		minor = atoi(parts[1])
	}
	if len(parts) > 2 {
		patch = atoi(parts[2])
	}
	return major, minor*100 + patch
}

// install downloads a Temurin JRE for the given major from the Adoptium API.
func (m *Manager) install(ctx context.Context, major int) (core.JavaInstall, error) {
	dest := filepath.Join(m.root, "java", strconv.Itoa(major))
	if p := findJava(dest); p != "" { // already extracted
		if mm, ver := probe(ctx, p); mm == major {
			return core.JavaInstall{Path: p, Major: mm, Version: ver, Source: "managed"}, nil
		}
	}

	osName := map[string]string{"windows": "windows", "darwin": "mac", "linux": "linux"}[runtime.GOOS]
	arch := map[string]string{"amd64": "x64", "arm64": "aarch64"}[runtime.GOARCH]
	if osName == "" || arch == "" {
		return core.JavaInstall{}, fmt.Errorf("unsupported platform %s/%s for auto Java install", runtime.GOOS, runtime.GOARCH)
	}
	url := fmt.Sprintf("https://api.adoptium.net/v3/binary/latest/%d/ga/%s/%s/jre/hotspot/normal/eclipse", major, osName, arch)

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := m.http.Do(req)
	if err != nil {
		return core.JavaInstall{}, fmt.Errorf("download java %d: %w", major, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return core.JavaInstall{}, fmt.Errorf("download java %d: %s", major, resp.Status)
	}

	if err := os.MkdirAll(dest, 0o755); err != nil {
		return core.JavaInstall{}, err
	}
	job := progress.Start(fmt.Sprintf("Java %d runtime", major))
	job.SetTotal(resp.ContentLength)
	if err := extractArchive(job.Wrap(resp.Body), dest); err != nil {
		job.Fail(err)
		return core.JavaInstall{}, fmt.Errorf("extract java %d: %w", major, err)
	}
	job.Done()

	p := findJava(dest)
	if p == "" {
		return core.JavaInstall{}, fmt.Errorf("java executable not found after extracting %d", major)
	}
	mm, ver := probe(ctx, p)
	return core.JavaInstall{Path: p, Major: mm, Version: ver, Source: "managed"}, nil
}

// findJava walks dir for a bin/<exe> java executable.
func findJava(dir string) string {
	name := exeName()
	var found string
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || found != "" {
			return nil
		}
		if !d.IsDir() && d.Name() == name && filepath.Base(filepath.Dir(path)) == "bin" {
			found = path
		}
		return nil
	})
	return found
}

// extractArchive picks the format from the archive's magic bytes, not the URL:
// GitHub's release redirect ends at a signed URL whose path carries no
// .zip/.tar.gz suffix (the filename is only in a query param), so sniffing the
// suffix wrongly treats Windows .zip JREs as tar.gz ("gzip: invalid header").
func extractArchive(r io.Reader, dest string) error {
	br := bufio.NewReader(r)
	sig, _ := br.Peek(4)
	switch {
	case bytes.HasPrefix(sig, []byte("PK")):
		return extractZip(br, dest)
	case len(sig) >= 2 && sig[0] == 0x1f && sig[1] == 0x8b:
		return extractTarGz(br, dest)
	default:
		return fmt.Errorf("unrecognized archive (magic %q)", sig)
	}
}

func extractZip(r io.Reader, dest string) error {
	// zip needs a ReaderAt; buffer to a temp file.
	tmp, err := os.CreateTemp("", "minego-jre-*.zip")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	size, err := io.Copy(tmp, r)
	if err != nil {
		return err
	}
	zr, err := zip.NewReader(tmp, size)
	if err != nil {
		return err
	}
	for _, f := range zr.File {
		if err := writeEntry(dest, f.Name, f.FileInfo(), func() (io.ReadCloser, error) { return f.Open() }); err != nil {
			return err
		}
	}
	return nil
}

func extractTarGz(r io.Reader, dest string) error {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		fi := h.FileInfo()
		rc := io.NopCloser(tr)
		if err := writeEntry(dest, h.Name, fi, func() (io.ReadCloser, error) { return rc, nil }); err != nil {
			return err
		}
	}
}

// writeEntry writes one archive entry, guarding against path traversal.
func writeEntry(dest, name string, fi os.FileInfo, open func() (io.ReadCloser, error)) error {
	target := filepath.Join(dest, name)
	if !strings.HasPrefix(target, filepath.Clean(dest)+string(os.PathSeparator)) {
		return fmt.Errorf("unsafe path in archive: %s", name)
	}
	if fi.IsDir() {
		return os.MkdirAll(target, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	rc, err := open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, fi.Mode()|0o200)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, rc)
	return err
}
