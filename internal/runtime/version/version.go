// Package version implements core.VersionManager against the official Mojang
// piston/launcher metadata endpoints.
package version

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"sync"
	"time"

	"minego/internal/core"
)

const manifestURL = "https://launchermeta.mojang.com/mc/game/version_manifest_v2.json"

type manifest struct {
	Latest struct {
		Release  string `json:"release"`
		Snapshot string `json:"snapshot"`
	} `json:"latest"`
	Versions []struct {
		ID          string    `json:"id"`
		Type        string    `json:"type"`
		URL         string    `json:"url"`
		ReleaseTime time.Time `json:"releaseTime"`
	} `json:"versions"`
}

type versionDetail struct {
	Downloads struct {
		Server struct {
			SHA1 string `json:"sha1"`
			Size int64  `json:"size"`
			URL  string `json:"url"`
		} `json:"server"`
	} `json:"downloads"`
	JavaVersion struct {
		MajorVersion int `json:"majorVersion"`
	} `json:"javaVersion"`
}

// Manager fetches and caches the Mojang version manifest.
type Manager struct {
	http *http.Client

	mu       sync.Mutex
	cached   *manifest
	cachedAt time.Time
	ttl      time.Duration
}

func New() *Manager {
	return &Manager{
		http: &http.Client{Timeout: 30 * time.Second},
		ttl:  5 * time.Minute,
	}
}

func (m *Manager) manifest(ctx context.Context) (*manifest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cached != nil && time.Since(m.cachedAt) < m.ttl {
		return m.cached, nil
	}
	var mf manifest
	if err := m.getJSON(ctx, manifestURL, &mf); err != nil {
		return nil, err
	}
	m.cached, m.cachedAt = &mf, time.Now()
	return &mf, nil
}

// List returns all versions, newest first.
func (m *Manager) List(ctx context.Context) ([]core.VersionInfo, error) {
	mf, err := m.manifest(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]core.VersionInfo, 0, len(mf.Versions))
	for _, v := range mf.Versions {
		out = append(out, core.VersionInfo{ID: v.ID, Type: v.Type, ReleaseTime: v.ReleaseTime})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ReleaseTime.After(out[j].ReleaseTime) })
	return out, nil
}

// Resolve returns the server-jar download for a specific version id.
func (m *Manager) Resolve(ctx context.Context, id string) (core.ServerDownload, error) {
	mf, err := m.manifest(ctx)
	if err != nil {
		return core.ServerDownload{}, err
	}
	var url string
	for _, v := range mf.Versions {
		if v.ID == id {
			url = v.URL
			break
		}
	}
	if url == "" {
		return core.ServerDownload{}, fmt.Errorf("version %q not found in manifest", id)
	}
	var d versionDetail
	if err := m.getJSON(ctx, url, &d); err != nil {
		return core.ServerDownload{}, err
	}
	if d.Downloads.Server.URL == "" {
		return core.ServerDownload{}, fmt.Errorf("version %q has no server download (too old?)", id)
	}
	return core.ServerDownload{
		URL:       d.Downloads.Server.URL,
		SHA1:      d.Downloads.Server.SHA1,
		Size:      d.Downloads.Server.Size,
		JavaMajor: d.JavaVersion.MajorVersion,
	}, nil
}

func (m *Manager) getJSON(ctx context.Context, url string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := m.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}
