package provider

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"minego/internal/progress"
	"minego/internal/runtime/files"
)

const modrinthAPI = "https://api.modrinth.com/v2"

// Modrinth is the open (no-API-key) content provider.
type Modrinth struct{ http *http.Client }

func NewModrinth() *Modrinth { return &Modrinth{http: newHTTP()} }

func (m *Modrinth) Name() string    { return "modrinth" }
func (m *Modrinth) Available() bool { return true }

func (m *Modrinth) Search(ctx context.Context, q Query) ([]Item, error) {
	facets := [][]string{{"project_type:" + string(q.Type)}}
	if q.Loader != "" {
		facets = append(facets, []string{"categories:" + q.Loader})
	}
	if q.GameVersion != "" {
		facets = append(facets, []string{"versions:" + q.GameVersion})
	}
	facetJSON, _ := json.Marshal(facets)
	limit := q.Limit
	if limit <= 0 {
		limit = 30
	}
	u := fmt.Sprintf("%s/search?query=%s&facets=%s&limit=%d&index=%s",
		modrinthAPI, url.QueryEscape(q.Text), url.QueryEscape(string(facetJSON)), limit, modrinthIndex(q.Sort))

	var resp struct {
		Hits []struct {
			ProjectID   string   `json:"project_id"`
			Slug        string   `json:"slug"`
			Title       string   `json:"title"`
			Author      string   `json:"author"`
			Description string   `json:"description"`
			Downloads   int64    `json:"downloads"`
			Categories  []string `json:"categories"`
			IconURL     string   `json:"icon_url"`
			ProjectType string   `json:"project_type"`
		} `json:"hits"`
	}
	if err := getJSON(ctx, m.http, u, nil, &resp); err != nil {
		return nil, err
	}
	out := make([]Item, 0, len(resp.Hits))
	for _, h := range resp.Hits {
		out = append(out, Item{
			ID: h.ProjectID, Slug: h.Slug, Title: h.Title, Author: h.Author,
			Description: h.Description, Downloads: h.Downloads, Categories: h.Categories,
			IconURL: h.IconURL, Provider: "modrinth", Type: ContentType(h.ProjectType),
		})
	}
	return out, nil
}

// modFile / modVersion are subsets of a Modrinth version object.
type modFile struct {
	Filename string `json:"filename"`
	URL      string `json:"url"`
	Primary  bool   `json:"primary"`
	Hashes   struct {
		SHA1 string `json:"sha1"`
	} `json:"hashes"`
}

type modVersion struct {
	Files        []modFile `json:"files"`
	Dependencies []struct {
		ProjectID      string `json:"project_id"`
		DependencyType string `json:"dependency_type"`
	} `json:"dependencies"`
}

func (m *Modrinth) Install(ctx context.Context, projectID, loader, gameVersion, destDir string) ([]string, error) {
	return m.install(ctx, projectID, loader, gameVersion, destDir, map[string]bool{})
}

func (m *Modrinth) install(ctx context.Context, projectID, loader, gv, destDir string, seen map[string]bool) ([]string, error) {
	if seen[projectID] {
		return nil, nil
	}
	seen[projectID] = true

	ver, err := m.bestVersion(ctx, projectID, loader, gv)
	if err != nil {
		return nil, err
	}
	file := primaryFile(ver)
	if file == nil {
		return nil, fmt.Errorf("no downloadable file for %s (loader %q, MC %q)", projectID, loader, gv)
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return nil, err
	}
	dst := filepath.Join(destDir, file.Filename)
	if err := download(ctx, m.http, file.URL, dst, file.Hashes.SHA1); err != nil {
		return nil, err
	}
	installed := []string{file.Filename}

	for _, d := range ver.Dependencies {
		if d.DependencyType == "required" && d.ProjectID != "" {
			sub, err := m.install(ctx, d.ProjectID, loader, gv, destDir, seen)
			if err != nil {
				return installed, fmt.Errorf("dependency %s: %w", d.ProjectID, err)
			}
			installed = append(installed, sub...)
		}
	}
	return installed, nil
}

// bestVersion returns the newest version matching loader+game version.
func (m *Modrinth) bestVersion(ctx context.Context, projectID, loader, gv string) (*modVersion, error) {
	u := modrinthAPI + "/project/" + url.PathEscape(projectID) + "/version"
	sep := "?"
	if loader != "" {
		u += sep + "loaders=" + url.QueryEscape(`["`+loader+`"]`)
		sep = "&"
	}
	if gv != "" {
		u += sep + "game_versions=" + url.QueryEscape(`["`+gv+`"]`)
	}
	var versions []modVersion
	if err := getJSON(ctx, m.http, u, nil, &versions); err != nil {
		return nil, err
	}
	if len(versions) == 0 {
		return nil, fmt.Errorf("no compatible version found")
	}
	return &versions[0], nil // Modrinth returns newest first
}

func primaryFile(v *modVersion) *modFile {
	for i := range v.Files {
		if v.Files[i].Primary {
			return &v.Files[i]
		}
	}
	if len(v.Files) > 0 {
		return &v.Files[0]
	}
	return nil
}

func modrinthIndex(sort string) string {
	switch sort {
	case "downloads":
		return "downloads"
	case "newest":
		return "newest"
	case "updated":
		return "updated"
	default:
		return "relevance"
	}
}

// mrIndex is the modrinth.index.json manifest inside an .mrpack.
type mrIndex struct {
	Name  string `json:"name"`
	Files []struct {
		Path      string   `json:"path"`
		Downloads []string `json:"downloads"`
		Hashes    struct {
			SHA1 string `json:"sha1"`
		} `json:"hashes"`
		Env *struct {
			Server string `json:"server"`
		} `json:"env"`
	} `json:"files"`
	Dependencies map[string]string `json:"dependencies"`
}

func (m *Modrinth) ResolveModpack(ctx context.Context, projectID, gameVersion string) (ModpackRef, error) {
	ver, err := m.bestVersion(ctx, projectID, "", gameVersion) // modpacks: don't filter by loader
	if err != nil {
		return ModpackRef{}, err
	}
	file := primaryFile(ver)
	if file == nil {
		return ModpackRef{}, fmt.Errorf("modpack has no downloadable file")
	}
	work, err := os.MkdirTemp("", "minego-mrpack-*")
	if err != nil {
		return ModpackRef{}, err
	}
	archive := filepath.Join(work, "pack.mrpack")
	if err := download(ctx, m.http, file.URL, archive, file.Hashes.SHA1); err != nil {
		os.RemoveAll(work)
		return ModpackRef{}, err
	}
	if err := files.Unzip(archive, work); err != nil {
		os.RemoveAll(work)
		return ModpackRef{}, err
	}
	idx, err := readMrIndex(work)
	if err != nil {
		os.RemoveAll(work)
		return ModpackRef{}, err
	}
	return ModpackRef{
		Provider: "modrinth", ProjectID: projectID, Name: idx.Name,
		MCVersion: idx.Dependencies["minecraft"], Loader: mrLoader(idx.Dependencies), WorkDir: work,
	}, nil
}

func (m *Modrinth) ApplyModpack(ctx context.Context, mp ModpackRef, destDir string) error {
	defer os.RemoveAll(mp.WorkDir)
	idx, err := readMrIndex(mp.WorkDir)
	if err != nil {
		return err
	}
	for _, f := range idx.Files {
		if f.Env != nil && f.Env.Server == "unsupported" {
			continue // client-only file
		}
		if IsServerBreaker(f.Path) {
			continue // mis-declares server support but crashes dedicated servers
		}
		if len(f.Downloads) == 0 {
			continue
		}
		dst, err := safeJoin(destDir, f.Path)
		if err != nil {
			return err
		}
		if err := download(ctx, m.http, f.Downloads[0], dst, f.Hashes.SHA1); err != nil {
			return fmt.Errorf("modpack file %s: %w", f.Path, err)
		}
	}
	// overrides + server-overrides are copied verbatim into the instance.
	for _, dir := range []string{"overrides", "server-overrides"} {
		if err := copyOverrides(filepath.Join(mp.WorkDir, dir), destDir); err != nil {
			return err
		}
	}
	return nil
}

func readMrIndex(work string) (*mrIndex, error) {
	b, err := os.ReadFile(filepath.Join(work, "modrinth.index.json"))
	if err != nil {
		return nil, fmt.Errorf("read mrpack index: %w", err)
	}
	var idx mrIndex
	if err := json.Unmarshal(b, &idx); err != nil {
		return nil, err
	}
	return &idx, nil
}

func mrLoader(deps map[string]string) string {
	switch {
	case deps["fabric-loader"] != "":
		return "fabric"
	case deps["quilt-loader"] != "":
		return "quilt"
	case deps["forge"] != "":
		return "forge"
	case deps["neoforge"] != "":
		return "neoforge"
	}
	return ""
}

// download fetches url to dst and verifies the sha1 when provided.
func download(ctx context.Context, hc *http.Client, url, dst, wantSHA1 string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "minego/0.1")
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: %s", url, resp.Status)
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	job := progress.Start(filepath.Base(dst))
	job.SetTotal(resp.ContentLength)
	h := sha1.New()
	if _, err := io.Copy(io.MultiWriter(f, h, job), resp.Body); err != nil {
		job.Fail(err)
		f.Close()
		os.Remove(tmp)
		return err
	}
	f.Close()
	job.Done()
	if wantSHA1 != "" {
		if got := hex.EncodeToString(h.Sum(nil)); got != wantSHA1 {
			os.Remove(tmp)
			return fmt.Errorf("sha1 mismatch for %s", filepath.Base(dst))
		}
	}
	return os.Rename(tmp, dst)
}
