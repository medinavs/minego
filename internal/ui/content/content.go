// Package content holds the mods/plugins/modpacks search + install bindings
// (Modrinth + CurseForge), both server-scoped and the global Browse view.
package content

import (
	"fmt"
	"path/filepath"
	"regexp"

	"minego/internal/core"
	"minego/internal/runtime"
	"minego/internal/runtime/provider"
	"minego/internal/ui"
)

type Content struct{ c *ui.Core }

func New(c *ui.Core) *Content { return &Content{c: c} }

// SearchContent searches providers for content compatible with the given server.
func (h *Content) SearchContent(serverID, text, contentType string) ([]provider.Item, error) {
	v, err := h.c.Servers.Get(h.c.Ctx, serverID)
	if err != nil {
		return nil, err
	}
	ct := provider.ContentType(contentType)
	items, errs := h.c.RT.Content.SearchAll(h.c.Ctx, provider.Query{
		Text:        text,
		Type:        ct,
		GameVersion: v.MCVersion,
		Loader:      loaderForContent(v.Type, ct),
		Limit:       40,
	})
	h.emitErrors(errs)
	return items, nil
}

// emitErrors surfaces per-provider search failures to the UI (e.g. an invalid
// CurseForge key) instead of silently dropping that provider's results.
func (h *Content) emitErrors(errs []error) {
	for _, e := range errs {
		h.c.Emit("provider:error", e.Error())
	}
}

// BrowseContent is a global (not server-scoped) search across providers with
// explicit filters, for the Browse view.
func (h *Content) BrowseContent(text, contentType, loader, gameVersion, sort string) ([]provider.Item, error) {
	items, errs := h.c.RT.Content.SearchAll(h.c.Ctx, provider.Query{
		Text:        text,
		Type:        provider.ContentType(contentType),
		Loader:      loader,
		GameVersion: gameVersion,
		Sort:        sort,
		Limit:       40,
	})
	h.emitErrors(errs)
	return items, nil
}

// InstallModpack resolves a modpack, provisions a new server instance for its
// loader + Minecraft version, then applies the pack's mods and overrides.
func (h *Content) InstallModpack(providerName, projectID, gameVersion, name string) (core.Server, error) {
	p := h.c.RT.Content.Get(providerName)
	if p == nil {
		return core.Server{}, core.ErrNotFound
	}
	mp, err := p.ResolveModpack(h.c.Ctx, projectID, gameVersion)
	if err != nil {
		return core.Server{}, err
	}
	if mp.MCVersion == "" {
		return core.Server{}, fmt.Errorf("could not determine the modpack's Minecraft version")
	}
	if name == "" {
		name = mp.Name
	}
	srv, err := h.c.Servers.Create(h.c.Ctx, runtime.CreateSpec{
		Name: name, Type: loaderToServerType(mp.Loader), MCVersion: mp.MCVersion, MemoryMB: h.c.DefaultRAM(),
	})
	if err != nil {
		return core.Server{}, fmt.Errorf("create instance: %w", err)
	}
	if err := p.ApplyModpack(h.c.Ctx, mp, srv.Dir); err != nil {
		return srv, fmt.Errorf("apply modpack (instance created): %w", err)
	}
	h.c.Notify("Modpack installed", name)
	return srv, nil
}

// InstallContent downloads a project (and required deps) into the correct folder.
func (h *Content) InstallContent(serverID, providerName, projectID, contentType string) ([]string, error) {
	v, err := h.c.Servers.Get(h.c.Ctx, serverID)
	if err != nil {
		return nil, err
	}
	p := h.c.RT.Content.Get(providerName)
	if p == nil {
		return nil, core.ErrNotFound
	}
	ct := provider.ContentType(contentType)
	dest := filepath.Join(v.Dir, contentDir(ct))
	return p.Install(h.c.Ctx, projectID, loaderForContent(v.Type, ct), v.MCVersion, dest)
}

// cfID extracts a numeric CurseForge Project ID from raw input (a bare number,
// or a string containing one). CurseForge project URLs are slug-based (no id),
// so users paste the Project ID shown on the project page's "About Project".
var cfID = regexp.MustCompile(`[0-9]{3,}`)

// LookupCurseForge resolves a CurseForge project by its numeric Project ID via
// the get-by-id endpoint (a fallback for keys blocked from search). The returned
// Item flows through the normal install path (modpack → new instance; otherwise
// pick a target server).
func (h *Content) LookupCurseForge(input string) (provider.Item, error) {
	id := cfID.FindString(input)
	if id == "" {
		return provider.Item{}, fmt.Errorf("enter the numeric CurseForge Project ID (on the project page under \"About Project\")")
	}
	cf, ok := h.c.RT.Content.Get("curseforge").(*provider.CurseForge)
	if !ok || !cf.Available() {
		return provider.Item{}, fmt.Errorf("add your CurseForge API key in Settings first")
	}
	return cf.GetByID(h.c.Ctx, id)
}

// SetCurseForgeKey stores and applies a CurseForge API key.
func (h *Content) SetCurseForgeKey(key string) error {
	h.c.RT.SetCurseForgeKey(key)
	return h.c.Settings.Set(h.c.Ctx, "curseforge_key", key)
}

func loaderToServerType(loader string) core.ServerType {
	switch loader {
	case "fabric":
		return core.Fabric
	case "quilt":
		return core.Quilt
	case "forge":
		return core.Forge
	case "neoforge":
		return core.NeoForge
	}
	return core.Vanilla
}

// loaderForContent returns the loader facet: only mods/plugins are loader-bound;
// resource packs, shaders and data packs are loader-agnostic.
func loaderForContent(t core.ServerType, ct provider.ContentType) string {
	if ct != provider.Mod && ct != provider.Plugin && ct != provider.Modpack {
		return ""
	}
	switch t {
	case core.Fabric:
		return "fabric"
	case core.Quilt:
		return "quilt"
	case core.Forge:
		return "forge"
	case core.NeoForge:
		return "neoforge"
	case core.Paper:
		return "paper"
	case core.Purpur:
		return "purpur"
	case core.Spigot:
		return "spigot"
	}
	return ""
}

func contentDir(ct provider.ContentType) string {
	switch ct {
	case provider.Plugin:
		return "plugins"
	case provider.ResourcePack:
		return "resourcepacks"
	case provider.Shader:
		return "shaderpacks"
	case provider.Datapack:
		return "datapacks"
	}
	return "mods"
}
