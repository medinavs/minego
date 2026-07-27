package crash

import (
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// This file identifies client-only mods that crash a dedicated server, by
// parsing a Forge/FML crash report. Big client modpacks (e.g. from CurseForge,
// whose manifests carry no client/server flags) bundle shaders, camera, and UI
// mods that reference client-only classes and abort mod loading on a server.

var (
	// A failing mixin names its source mod: "… from mod X] … FAILED during APPLY".
	reMixinFromMod = regexp.MustCompile(`from mod ([A-Za-z0-9_]+)\][^\n]*FAILED during APPLY`)
	// "Mod File: <path>/<name>.jar"
	reModFile = regexp.MustCompile(`Mod File:.*[/\\]([^/\\\n]+\.jar)`)
	// A stack frame's owning jar: "~[<name>.jar%…".
	reJarFrame = regexp.MustCompile(`~\[([A-Za-z0-9_.+\-]+\.jar)`)
)

// infraJarPrefixes match loader/runtime jars that must never be disabled. They
// are matched by prefix, not substring, because many mod jars are named
// "<mod>-forge-<ver>.jar" and must not be mistaken for the Forge loader itself.
var infraJarPrefixes = []string{
	"forge-", "fmlloader", "fmlcore", "minecraft", "server-", "client-extra",
	"bootstraplauncher", "securejarhandler", "modlauncher", "mixin-", "eventbus",
	"connector", "javafmllanguage", "kotlinforforge", "lowcodefml",
	"accesstransformers", "fabric-loader", "fabric-api",
}

func isInfraJar(jar string) bool {
	j := strings.ToLower(jar)
	for _, p := range infraJarPrefixes {
		if strings.HasPrefix(j, p) {
			return true
		}
	}
	return false
}

// norm reduces a name to lowercase alphanumerics for loose id↔jar matching.
func norm(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// SuspectClientJars parses an FML/Forge crash report and returns the basenames
// of jars in `mods` that are client-only mods loaded on a dedicated server.
// Best effort; it never returns loader/runtime (infrastructure) jars.
func SuspectClientJars(report string, mods []string) []string {
	present := map[string]bool{}
	for _, m := range mods {
		present[m] = true
	}
	want := map[string]bool{}

	// A failing mixin blames its source mod (e.g. create fails because of
	// shouldersurfing's mixin — disable shouldersurfing, not create).
	addByID := func(id string) {
		nid := norm(id)
		if nid == "" {
			return
		}
		for _, jar := range mods {
			if !isInfraJar(jar) && strings.Contains(norm(jar), nid) {
				want[jar] = true
			}
		}
	}
	for _, m := range reMixinFromMod.FindAllStringSubmatch(report, -1) {
		addByID(m[1])
	}

	for _, block := range splitModBlocks(report) {
		switch {
		case strings.Contains(block, "clientside only mod ["):
			// The block's own mod declared itself client-only.
			if mm := reModFile.FindStringSubmatch(block); mm != nil {
				j := filepath.Base(mm[1])
				if present[j] && !isInfraJar(j) {
					want[j] = true
				}
			}
		case strings.Contains(block, "invalid dist DEDICATED_SERVER"):
			// A mod loaded a client-only class; the culprit is the first mod jar
			// in the stack (a caller like "framework" appears deeper — skip it).
			if j := firstModJar(block, present); j != "" {
				want[j] = true
			}
		}
	}

	out := make([]string, 0, len(want))
	for j := range want {
		out = append(out, j)
	}
	sort.Strings(out)
	return out
}

// splitModBlocks splits a crash report into its per-mod ("-- MOD x --") sections.
func splitModBlocks(report string) []string {
	parts := strings.Split(report, "-- MOD ")
	if len(parts) <= 1 {
		return []string{report}
	}
	blocks := parts[1:]
	for i, b := range blocks {
		if idx := strings.Index(b, "-- System Details --"); idx >= 0 {
			blocks[i] = b[:idx]
		}
	}
	return blocks
}

// firstModJar returns the first present, non-infrastructure jar named in a
// block's stack frames (top-down = closest to the failing class).
func firstModJar(block string, present map[string]bool) string {
	for _, m := range reJarFrame.FindAllStringSubmatch(block, -1) {
		if j := m[1]; present[j] && !isInfraJar(j) {
			return j
		}
	}
	return ""
}
