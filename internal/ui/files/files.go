// Package files holds the file-manager, server.properties and world bindings.
// All paths are relative to the server directory (traversal-guarded in the
// runtime/files package).
package files

import (
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	rf "minego/internal/runtime/files"
	"minego/internal/ui"
)

type Files struct{ c *ui.Core }

func New(c *ui.Core) *Files { return &Files{c: c} }

func (f *Files) ListFiles(id, rel string) ([]rf.Entry, error) {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return nil, err
	}
	return rf.List(base, rel)
}

func (f *Files) ReadFile(id, rel string) (string, error) {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return "", err
	}
	return rf.Read(base, rel)
}

func (f *Files) SaveFile(id, rel, content string) error {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return err
	}
	return rf.Write(base, rel, content)
}

func (f *Files) CreateFolder(id, rel string) error {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return err
	}
	return rf.Mkdir(base, rel)
}

func (f *Files) CreateFile(id, rel string) error {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return err
	}
	return rf.Touch(base, rel)
}

func (f *Files) DeletePath(id, rel string) error {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return err
	}
	return rf.Delete(base, rel)
}

func (f *Files) RenamePath(id, rel, newName string) error {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return err
	}
	return rf.Rename(base, rel, newName)
}

// UploadFile opens a picker and copies the chosen file into base/relDir.
func (f *Files) UploadFile(id, relDir string) (string, error) {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return "", err
	}
	src, err := wruntime.OpenFileDialog(f.c.Ctx, wruntime.OpenDialogOptions{Title: "Upload file"})
	if err != nil || src == "" {
		return "", err
	}
	return src, rf.CopyInto(base, relDir, src)
}

// DownloadFile opens a save dialog and copies base/rel out to it.
func (f *Files) DownloadFile(id, rel string) error {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return err
	}
	dst, err := wruntime.SaveFileDialog(f.c.Ctx, wruntime.SaveDialogOptions{Title: "Save as", DefaultFilename: baseName(rel)})
	if err != nil || dst == "" {
		return err
	}
	return rf.CopyOut(base, rel, dst)
}

// --- server.properties visual editor ---

func (f *Files) GetProperties(id string) ([]rf.Prop, error) {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return nil, err
	}
	return rf.ReadProperties(base)
}

func (f *Files) SetProperties(id string, props []rf.Prop) error {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return err
	}
	return rf.WriteProperties(base, props)
}

// --- World management ---

func (f *Files) ListWorlds(id string) ([]string, error) {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return nil, err
	}
	return rf.ListWorlds(base)
}

func (f *Files) DeleteWorld(id, name string) error {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return err
	}
	return rf.DeleteWorld(base, name)
}

func (f *Files) ResetWorld(id, name string) error {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return err
	}
	return rf.ResetWorld(base, name)
}

func (f *Files) DuplicateWorld(id, name, newName string) error {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return err
	}
	return rf.DuplicateWorld(base, name, newName)
}

func (f *Files) ImportWorld(id string) error {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return err
	}
	src, err := wruntime.OpenFileDialog(f.c.Ctx, wruntime.OpenDialogOptions{
		Title:   "Import world (.zip)",
		Filters: []wruntime.FileFilter{{DisplayName: "Zip archives", Pattern: "*.zip"}},
	})
	if err != nil || src == "" {
		return err
	}
	return rf.ImportWorld(base, src)
}

func (f *Files) ExportWorld(id, name string) error {
	base, err := f.c.ServerDir(id)
	if err != nil {
		return err
	}
	dst, err := wruntime.SaveFileDialog(f.c.Ctx, wruntime.SaveDialogOptions{
		Title: "Export world", DefaultFilename: name + ".zip",
	})
	if err != nil || dst == "" {
		return err
	}
	return rf.ExportWorld(base, name, dst)
}

func baseName(rel string) string {
	for i := len(rel) - 1; i >= 0; i-- {
		if rel[i] == '/' || rel[i] == '\\' {
			return rel[i+1:]
		}
	}
	if rel == "" {
		return "download"
	}
	return rel
}
