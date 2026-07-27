// Package system holds machine-info, version-list, settings and open-URL
// bindings — the app-wide (not server-scoped) surface.
package system

import (
	stdruntime "runtime"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"minego/internal/core"
	"minego/internal/ui"
)

type System struct{ c *ui.Core }

func New(c *ui.Core) *System { return &System{c: c} }

func (s *System) ListVersions() ([]core.VersionInfo, error) { return s.c.RT.Versions.List(s.c.Ctx) }

// OpenURL opens a link in the user's default browser.
func (s *System) OpenURL(url string) { wruntime.BrowserOpenURL(s.c.Ctx, url) }

// SysInfo is the machine snapshot for the dashboard / first-launch screen.
type SysInfo struct {
	CPUModel    string             `json:"cpuModel"`
	CPUCores    int                `json:"cpuCores"`
	RAMTotalMB  uint64             `json:"ramTotalMB"`
	RAMUsedMB   uint64             `json:"ramUsedMB"`
	DiskTotalMB uint64             `json:"diskTotalMB"`
	DiskFreeMB  uint64             `json:"diskFreeMB"`
	DataDir     string             `json:"dataDir"`
	Java        []core.JavaInstall `json:"java"`
}

func (s *System) SystemInfo() SysInfo {
	si := SysInfo{DataDir: s.c.Root, CPUCores: stdruntime.NumCPU()}
	if info, err := cpu.Info(); err == nil && len(info) > 0 {
		si.CPUModel = info[0].ModelName
	}
	if vm, err := mem.VirtualMemory(); err == nil {
		si.RAMTotalMB = vm.Total / 1048576
		si.RAMUsedMB = vm.Used / 1048576
	}
	if du, err := disk.Usage(s.c.Root); err == nil {
		si.DiskTotalMB = du.Total / 1048576
		si.DiskFreeMB = du.Free / 1048576
	}
	si.Java, _ = s.c.RT.Java.Detect(s.c.Ctx)
	return si
}

// GetSettings returns all stored application settings as a key/value map.
func (s *System) GetSettings() (map[string]string, error) { return s.c.Settings.All(s.c.Ctx) }

// SetSetting stores one application setting. The CurseForge key is also applied
// to the live provider immediately.
func (s *System) SetSetting(key, value string) error {
	if key == "curseforge_key" {
		s.c.RT.SetCurseForgeKey(value)
	}
	return s.c.Settings.Set(s.c.Ctx, key, value)
}
