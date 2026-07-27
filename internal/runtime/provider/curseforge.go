package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"minego/internal/runtime/files"
)

// CurseForge uses the CurseForge Core API v1. It requires a personal API key
// (curseforge.com/console/keys) because CurseForge does not permit shipping a
// shared key. Set it via SetKey; Available() reports false until then.
//
// ponytail: implemented to the documented API but UNVERIFIED here (no key
// available at build time). Some mods set allowModDistribution=false, which
// makes downloadUrl null — those surface as a clear "download blocked" error.
type CurseForge struct {
	http *http.Client
	mu   sync.RWMutex
	key  string
}

func NewCurseForge() *CurseForge { return &CurseForge{http: newHTTP()} }

func (c *CurseForge) Name() string { return "curseforge" }

func (c *CurseForge) SetKey(k string) { c.mu.Lock(); c.key = strings.TrimSpace(k); c.mu.Unlock() }

func (c *CurseForge) apiKey() string { c.mu.RLock(); defer c.mu.RUnlock(); return c.key }

func (c *CurseForge) Available() bool { return c.apiKey() != "" }

const cfAPI = "https://api.curseforge.com"
const cfGameMinecraft = 432

func cfClassID(t ContentType) int {
	switch t {
	case Mod:
		return 6
	case Plugin:
		return 5
	case Modpack:
		return 4471
	case ResourcePack:
		return 12
	case Shader:
		return 6552
	}
	return 6
}

// cfLoaderType maps a loader name to CurseForge's modLoaderType enum (0 = any).
func cfLoaderType(loader string) int {
	switch loader {
	case "forge":
		return 1
	case "fabric":
		return 4
	case "quilt":
		return 5
	case "neoforge":
		return 6
	}
	return 0
}

func (c *CurseForge) headers() map[string]string {
	return map[string]string{"x-api-key": c.apiKey(), "Accept": "application/json"}
}

func (c *CurseForge) Search(ctx context.Context, q Query) ([]Item, error) {
	if !c.Available() {
		return nil, fmt.Errorf("CurseForge API key not set")
	}
	limit := q.Limit
	if limit <= 0 {
		limit = 30
	}
	u := fmt.Sprintf("%s/v1/mods/search?gameId=%d&classId=%d&searchFilter=%s&pageSize=%d&sortField=%d&sortOrder=desc",
		cfAPI, cfGameMinecraft, cfClassID(q.Type), url.QueryEscape(q.Text), limit, cfSortField(q.Sort))
	if q.GameVersion != "" {
		u += "&gameVersion=" + url.QueryEscape(q.GameVersion)
	}
	if lt := cfLoaderType(q.Loader); lt != 0 {
		u += fmt.Sprintf("&modLoaderType=%d", lt)
	}

	var resp struct {
		Data []struct {
			ID            int    `json:"id"`
			Name          string `json:"name"`
			Slug          string `json:"slug"`
			Summary       string `json:"summary"`
			DownloadCount int64  `json:"downloadCount"`
			Authors       []struct {
				Name string `json:"name"`
			} `json:"authors"`
			Logo struct {
				URL string `json:"url"`
			} `json:"logo"`
			Categories []struct {
				Name string `json:"name"`
			} `json:"categories"`
		} `json:"data"`
	}
	if err := getJSON(ctx, c.http, u, c.headers(), &resp); err != nil {
		return nil, err
	}
	out := make([]Item, 0, len(resp.Data))
	for _, d := range resp.Data {
		author := ""
		if len(d.Authors) > 0 {
			author = d.Authors[0].Name
		}
		cats := make([]string, 0, len(d.Categories))
		for _, cat := range d.Categories {
			cats = append(cats, cat.Name)
		}
		out = append(out, Item{
			ID: fmt.Sprint(d.ID), Slug: d.Slug, Title: d.Name, Author: author,
			Description: d.Summary, Downloads: d.DownloadCount, Categories: cats,
			IconURL: d.Logo.URL, Provider: "curseforge", Type: q.Type,
		})
	}
	return out, nil
}

// cfTypeFromClass maps a CurseForge classId back to a ContentType.
func cfTypeFromClass(classID int) ContentType {
	switch classID {
	case 5:
		return Plugin
	case 4471:
		return Modpack
	case 12:
		return ResourcePack
	case 6552:
		return Shader
	}
	return Mod
}

// GetByID fetches a single project by its numeric CurseForge Project ID. This
// uses /v1/mods/{id} (not the search endpoint, which some keys are blocked from),
// so it powers the "install by Project ID" fallback.
func (c *CurseForge) GetByID(ctx context.Context, id string) (Item, error) {
	if !c.Available() {
		return Item{}, fmt.Errorf("CurseForge API key not set")
	}
	var resp struct {
		Data struct {
			ID            int    `json:"id"`
			Name          string `json:"name"`
			Slug          string `json:"slug"`
			Summary       string `json:"summary"`
			DownloadCount int64  `json:"downloadCount"`
			ClassID       int    `json:"classId"`
			Authors       []struct {
				Name string `json:"name"`
			} `json:"authors"`
			Logo struct {
				URL string `json:"url"`
			} `json:"logo"`
			Categories []struct {
				Name string `json:"name"`
			} `json:"categories"`
		} `json:"data"`
	}
	if err := getJSON(ctx, c.http, fmt.Sprintf("%s/v1/mods/%s", cfAPI, url.PathEscape(id)), c.headers(), &resp); err != nil {
		return Item{}, err
	}
	d := resp.Data
	if d.ID == 0 {
		return Item{}, fmt.Errorf("no CurseForge project with id %s", id)
	}
	author := ""
	if len(d.Authors) > 0 {
		author = d.Authors[0].Name
	}
	cats := make([]string, 0, len(d.Categories))
	for _, cat := range d.Categories {
		cats = append(cats, cat.Name)
	}
	return Item{
		ID: fmt.Sprint(d.ID), Slug: d.Slug, Title: d.Name, Author: author,
		Description: d.Summary, Downloads: d.DownloadCount, Categories: cats,
		IconURL: d.Logo.URL, Provider: "curseforge", Type: cfTypeFromClass(d.ClassID),
	}, nil
}

func cfSortField(sort string) int {
	switch sort {
	case "downloads":
		return 6 // TotalDownloads
	case "updated", "newest":
		return 3 // LastUpdated
	default:
		return 2 // Popularity
	}
}

// cfManifest is the manifest.json inside a CurseForge modpack zip.
type cfManifest struct {
	Minecraft struct {
		Version    string `json:"version"`
		ModLoaders []struct {
			ID      string `json:"id"` // e.g. "forge-47.2.0"
			Primary bool   `json:"primary"`
		} `json:"modLoaders"`
	} `json:"minecraft"`
	Files []struct {
		ProjectID int `json:"projectID"`
		FileID    int `json:"fileID"`
	} `json:"files"`
	Overrides string `json:"overrides"`
	Name      string `json:"name"`
}

func (c *CurseForge) ResolveModpack(ctx context.Context, projectID, gameVersion string) (ModpackRef, error) {
	if !c.Available() {
		return ModpackRef{}, fmt.Errorf("CurseForge API key not set")
	}
	// Newest file for the modpack project.
	var resp struct {
		Data []struct {
			DownloadURL string `json:"downloadUrl"`
		} `json:"data"`
	}
	if err := getJSON(ctx, c.http, fmt.Sprintf("%s/v1/mods/%s/files?pageSize=1", cfAPI, url.PathEscape(projectID)), c.headers(), &resp); err != nil {
		return ModpackRef{}, err
	}
	if len(resp.Data) == 0 || resp.Data[0].DownloadURL == "" {
		return ModpackRef{}, fmt.Errorf("no downloadable modpack file (author may have disabled it)")
	}
	work, err := os.MkdirTemp("", "minego-cfpack-*")
	if err != nil {
		return ModpackRef{}, err
	}
	archive := filepath.Join(work, "pack.zip")
	if err := download(ctx, c.http, resp.Data[0].DownloadURL, archive, ""); err != nil {
		os.RemoveAll(work)
		return ModpackRef{}, err
	}
	if err := files.Unzip(archive, work); err != nil {
		os.RemoveAll(work)
		return ModpackRef{}, err
	}
	man, err := readCFManifest(work)
	if err != nil {
		os.RemoveAll(work)
		return ModpackRef{}, err
	}
	loader := ""
	if len(man.Minecraft.ModLoaders) > 0 {
		loader = strings.SplitN(man.Minecraft.ModLoaders[0].ID, "-", 2)[0]
	}
	return ModpackRef{
		Provider: "curseforge", ProjectID: projectID, Name: man.Name,
		MCVersion: man.Minecraft.Version, Loader: loader, WorkDir: work,
	}, nil
}

func (c *CurseForge) ApplyModpack(ctx context.Context, mp ModpackRef, destDir string) error {
	defer os.RemoveAll(mp.WorkDir)
	man, err := readCFManifest(mp.WorkDir)
	if err != nil {
		return err
	}
	modsDir := filepath.Join(destDir, "mods")
	if err := os.MkdirAll(modsDir, 0o755); err != nil {
		return err
	}
	for _, f := range man.Files {
		var fr struct {
			Data struct {
				FileName    string `json:"fileName"`
				DownloadURL string `json:"downloadUrl"`
			} `json:"data"`
		}
		u := fmt.Sprintf("%s/v1/mods/%d/files/%d", cfAPI, f.ProjectID, f.FileID)
		if err := getJSON(ctx, c.http, u, c.headers(), &fr); err != nil {
			return err
		}
		if fr.Data.DownloadURL == "" {
			continue // author disabled distribution for this file; skip
		}
		if IsServerBreaker(fr.Data.FileName) {
			continue // client-only mod that crashes dedicated servers
		}
		if err := download(ctx, c.http, fr.Data.DownloadURL, filepath.Join(modsDir, fr.Data.FileName), ""); err != nil {
			return err
		}
	}
	overrides := man.Overrides
	if overrides == "" {
		overrides = "overrides"
	}
	return copyOverrides(filepath.Join(mp.WorkDir, overrides), destDir)
}

func readCFManifest(work string) (*cfManifest, error) {
	b, err := os.ReadFile(filepath.Join(work, "manifest.json"))
	if err != nil {
		return nil, fmt.Errorf("read modpack manifest: %w", err)
	}
	var man cfManifest
	if err := json.Unmarshal(b, &man); err != nil {
		return nil, err
	}
	return &man, nil
}

func (c *CurseForge) Install(ctx context.Context, projectID, loader, gameVersion, destDir string) ([]string, error) {
	return c.install(ctx, projectID, loader, gameVersion, destDir, map[string]bool{})
}

func (c *CurseForge) install(ctx context.Context, projectID, loader, gv, destDir string, seen map[string]bool) ([]string, error) {
	if seen[projectID] {
		return nil, nil
	}
	seen[projectID] = true

	u := fmt.Sprintf("%s/v1/mods/%s/files?pageSize=20", cfAPI, url.PathEscape(projectID))
	if gv != "" {
		u += "&gameVersion=" + url.QueryEscape(gv)
	}
	if lt := cfLoaderType(loader); lt != 0 {
		u += fmt.Sprintf("&modLoaderType=%d", lt)
	}
	var resp struct {
		Data []struct {
			FileName     string `json:"fileName"`
			DownloadURL  string `json:"downloadUrl"`
			Dependencies []struct {
				ModID        int `json:"modId"`
				RelationType int `json:"relationType"` // 3 = required
			} `json:"dependencies"`
		} `json:"data"`
	}
	if err := getJSON(ctx, c.http, u, c.headers(), &resp); err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("no compatible file for CurseForge project %s", projectID)
	}
	file := resp.Data[0]
	if file.DownloadURL == "" {
		return nil, fmt.Errorf("%s: the author disabled third-party downloads; install it manually", file.FileName)
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return nil, err
	}
	dst := filepath.Join(destDir, file.FileName)
	if err := download(ctx, c.http, file.DownloadURL, dst, ""); err != nil {
		return nil, err
	}
	installed := []string{file.FileName}
	for _, d := range file.Dependencies {
		if d.RelationType == 3 {
			sub, err := c.install(ctx, fmt.Sprint(d.ModID), loader, gv, destDir, seen)
			if err != nil {
				return installed, fmt.Errorf("dependency %d: %w", d.ModID, err)
			}
			installed = append(installed, sub...)
		}
	}
	return installed, nil
}
