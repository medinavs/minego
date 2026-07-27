// Package provider is a common abstraction over content platforms (Modrinth,
// CurseForge) for browsing and installing mods, plugins, modpacks, resource
// packs, shaders, and data packs. Each platform is one Provider behind the same
// interface, so the UI treats them transparently.
package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// ContentType is what kind of content to search/install.
type ContentType string

const (
	Mod          ContentType = "mod"
	Plugin       ContentType = "plugin"
	Modpack      ContentType = "modpack"
	ResourcePack ContentType = "resourcepack"
	Shader       ContentType = "shader"
	Datapack     ContentType = "datapack"
)

// Query describes a content search.
type Query struct {
	Text        string      `json:"text"`
	Type        ContentType `json:"type"`
	Loader      string      `json:"loader"`      // fabric/forge/paper/… ("" = any)
	GameVersion string      `json:"gameVersion"` // "1.21.1" ("" = any)
	Sort        string      `json:"sort"`        // relevance|downloads|newest|updated
	Limit       int         `json:"limit"`
}

// ModpackRef is a resolved modpack ready to apply. WorkDir is a temp directory
// the pack has been extracted into; ApplyModpack consumes and removes it.
type ModpackRef struct {
	Provider  string `json:"provider"`
	ProjectID string `json:"projectID"`
	Name      string `json:"name"`
	MCVersion string `json:"mcVersion"`
	Loader    string `json:"loader"` // fabric/quilt/forge/neoforge/"" (vanilla)
	WorkDir   string `json:"-"`
}

// Item is a normalized search result across providers.
type Item struct {
	ID          string      `json:"id"`   // provider-specific project id
	Slug        string      `json:"slug"`
	Title       string      `json:"title"`
	Author      string      `json:"author"`
	Description string      `json:"description"`
	Downloads   int64       `json:"downloads"`
	Categories  []string    `json:"categories"`
	IconURL     string      `json:"iconURL"`
	Provider    string      `json:"provider"` // "modrinth" | "curseforge"
	Type        ContentType `json:"type"`
}

// Provider is a content platform.
type Provider interface {
	Name() string
	Available() bool // e.g. false if an API key is required but unset
	Search(ctx context.Context, q Query) ([]Item, error)
	// Install downloads the best file for the project (plus required
	// dependencies) into destDir, returning installed filenames.
	Install(ctx context.Context, projectID, loader, gameVersion, destDir string) ([]string, error)
	// ResolveModpack downloads and extracts a modpack, reading its manifest to
	// determine the loader and Minecraft version (so the caller can provision an
	// instance) without applying files yet.
	ResolveModpack(ctx context.Context, projectID, gameVersion string) (ModpackRef, error)
	// ApplyModpack downloads the pack's files and copies its overrides into
	// destDir, then removes the pack's WorkDir.
	ApplyModpack(ctx context.Context, m ModpackRef, destDir string) error
}

// Registry holds the enabled providers.
type Registry struct{ providers []Provider }

func NewRegistry(ps ...Provider) *Registry { return &Registry{providers: ps} }

// SearchAll fans out to every available provider, returning combined results
// plus any per-provider errors (labeled by provider) so the caller can surface
// them — one platform failing must not silently hide the other.
func (r *Registry) SearchAll(ctx context.Context, q Query) ([]Item, []error) {
	var out []Item
	var errs []error
	for _, p := range r.providers {
		if !p.Available() {
			continue
		}
		items, err := p.Search(ctx, q)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p.Name(), err))
			continue
		}
		out = append(out, items...)
	}
	return out, errs
}

// Search returns combined results; it only errors when every provider failed.
func (r *Registry) Search(ctx context.Context, q Query) ([]Item, error) {
	out, errs := r.SearchAll(ctx, q)
	if len(out) == 0 && len(errs) > 0 {
		return nil, errs[0]
	}
	return out, nil
}

// Get returns a provider by name.
func (r *Registry) Get(name string) Provider {
	for _, p := range r.providers {
		if p.Name() == name {
			return p
		}
	}
	return nil
}

// --- shared http helpers ---

func newHTTP() *http.Client { return &http.Client{Timeout: 5 * time.Minute} }

func getJSON(ctx context.Context, hc *http.Client, url string, headers map[string]string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "minego/0.1 (github.com/minego)")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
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
