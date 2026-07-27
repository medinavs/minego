package ops

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"minego/internal/core"
	"minego/internal/runtime/crash"
)

// maxHealAttempts caps auto-heal restarts per server per app session so a pack
// that keeps crashing for other reasons can't loop forever.
const maxHealAttempts = 8

// autoHeal handles a startup crash caused by client-only mods: it reads the
// server's latest crash report, disables the implicated mod jars, and restarts.
// Returns true if it disabled mods and kicked off a restart (so the caller skips
// the normal crash notification). It always notifies the user of what it did.
func (o *Ops) autoHeal(id, name string) bool {
	v, err := o.c.Servers.Get(o.c.Ctx, id)
	if err != nil || !isModded(v.Type) {
		return false
	}

	o.mu.Lock()
	attempts := o.healAttempts[id]
	o.mu.Unlock()
	if attempts >= maxHealAttempts {
		o.c.Notify("⚠ "+name+": couldn't auto-fix",
			"Disabled the client-only mods it reported, but it still crashes. This modpack likely needs its dedicated server pack.")
		return false
	}

	report := latestCrashReport(v.Dir)
	if report == "" {
		return false
	}
	modsDir := filepath.Join(v.Dir, "mods")
	suspects := crash.SuspectClientJars(report, listJars(modsDir))
	if len(suspects) == 0 {
		return false
	}

	disabled := make([]string, 0, len(suspects))
	for _, j := range suspects {
		if err := os.Rename(filepath.Join(modsDir, j), filepath.Join(modsDir, j+".disabled")); err == nil {
			disabled = append(disabled, j)
		}
	}
	if len(disabled) == 0 {
		return false
	}

	o.mu.Lock()
	o.healAttempts[id]++
	o.mu.Unlock()

	o.c.Emit("server:autoheal", map[string]any{"id": id, "disabled": disabled})
	o.c.Notify(name+": disabled "+strconv.Itoa(len(disabled))+" client-only mod(s)",
		"These crash a dedicated server. Restarting… ("+strings.Join(disabled, ", ")+")")

	// Restart shortly after, letting the exited process fully settle.
	go func() {
		time.Sleep(1500 * time.Millisecond)
		if err := o.c.Servers.Start(o.c.Ctx, id); err == nil {
			o.c.AttachConsole(id)
		}
	}()
	return true
}

func isModded(t core.ServerType) bool {
	switch t {
	case core.Fabric, core.Quilt, core.Forge, core.NeoForge:
		return true
	}
	return false
}

// listJars returns the .jar filenames in a mods directory (ignores .disabled).
func listJars(modsDir string) []string {
	entries, err := os.ReadDir(modsDir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".jar") {
			out = append(out, e.Name())
		}
	}
	return out
}

// latestCrashReport returns the contents of the newest file in <dir>/crash-reports.
func latestCrashReport(dir string) string {
	crashDir := filepath.Join(dir, "crash-reports")
	entries, err := os.ReadDir(crashDir)
	if err != nil {
		return ""
	}
	type rep struct {
		path string
		mod  time.Time
	}
	var reps []rep
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if info, err := e.Info(); err == nil {
			reps = append(reps, rep{filepath.Join(crashDir, e.Name()), info.ModTime()})
		}
	}
	if len(reps) == 0 {
		return ""
	}
	sort.Slice(reps, func(i, j int) bool { return reps[i].mod.After(reps[j].mod) })
	b, err := os.ReadFile(reps[0].path)
	if err != nil {
		return ""
	}
	return string(b)
}
