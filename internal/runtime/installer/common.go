package installer

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"minego/internal/core"
	"minego/internal/progress"
)

// userAgent identifies Minego to APIs that require one (e.g. PaperMC fill).
const userAgent = "minego/0.1 (+https://github.com/minego)"

func newHTTP() *http.Client { return &http.Client{Timeout: 10 * time.Minute} }

// fetch downloads url to dest. If want != "" and h != nil, it verifies the
// hex-encoded digest and fails on mismatch.
func fetch(ctx context.Context, hc *http.Client, url, dest, want string, h hash.Hash) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", url, resp.Status)
	}

	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	job := progress.Start(filepath.Base(dest))
	job.SetTotal(resp.ContentLength)
	w := []io.Writer{f, job}
	if h != nil {
		w = append(w, h)
	}
	if _, err := io.Copy(io.MultiWriter(w...), resp.Body); err != nil {
		job.Fail(err)
		f.Close()
		os.Remove(tmp)
		return err
	}
	f.Close()
	job.Done()

	if want != "" && h != nil {
		if got := hex.EncodeToString(h.Sum(nil)); got != want {
			os.Remove(tmp)
			return fmt.Errorf("hash mismatch for %s: got %s want %s", url, got, want)
		}
	}
	return os.Rename(tmp, dest)
}

// getJSON fetches and decodes a JSON document.
func getJSON(ctx context.Context, hc *http.Client, url string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}

// writeBaseFiles accepts the EULA and writes a starter server.properties if one
// does not already exist. Shared by all jar-based installers.
func writeBaseFiles(s core.Server) error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(s.Dir, "eula.txt"),
		[]byte("# accepted via Minego\neula=true\n"), 0o644); err != nil {
		return err
	}
	props := filepath.Join(s.Dir, "server.properties")
	if _, err := os.Stat(props); os.IsNotExist(err) {
		content := fmt.Sprintf("motd=%s\nmax-players=20\nonline-mode=true\ndifficulty=normal\ngamemode=survival\npvp=true\n", s.Name)
		return os.WriteFile(props, []byte(content), 0o644)
	}
	return nil
}
