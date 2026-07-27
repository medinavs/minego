package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/gen2brain/beeep"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"minego/internal/app"
	"minego/internal/progress"
	"minego/internal/runtime"
	"minego/internal/store"
	"minego/internal/ui"
	"minego/internal/ui/content"
	"minego/internal/ui/files"
	"minego/internal/ui/ops"
	"minego/internal/ui/players"
	"minego/internal/ui/playit"
	"minego/internal/ui/servers"
	"minego/internal/ui/system"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

func main() {
	root := dataRoot()
	if err := os.MkdirAll(root, 0o755); err != nil {
		log.Fatal(err)
	}

	beeep.AppName = "Minego"
	iconPath := filepath.Join(root, "appicon.png")
	_ = os.WriteFile(iconPath, appIcon, 0o644)
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	db, err := store.Open(filepath.Join(root, "minego.db"))
	if err != nil {
		log.Fatal(fmt.Errorf("open database: %w", err))
	}

	rt := runtime.New(root)
	svc := app.NewServerService(rt, store.NewServerRepo(db), logger)
	settings := store.NewSettingsRepo(db)

	core := ui.NewCore(root, rt, svc, settings, logger)
	core.IconPath = iconPath
	srv := servers.New(core)
	opsH := ops.New(core, store.NewScheduleRepo(db))

	startup := func(ctx context.Context) {
		core.Ctx = ctx
		if key, ok, _ := settings.Get(ctx, "curseforge_key"); ok && key != "" {
			rt.SetCurseForgeKey(key)
		}
		progress.OnUpdate(func(s []progress.Snapshot) { core.Emit("downloads", s) })
		opsH.Start()
	}
	shutdown := func(context.Context) {
		opsH.Stop()
		srv.StopAll()
	}

	err = wails.Run(&options.App{
		Title:            "Minego",
		Width:            1560,
		Height:           920,
		MinWidth:         1120,
		MinHeight:        700,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 15, G: 16, B: 20, A: 1},
		OnStartup:        startup,
		OnShutdown:       shutdown,
		Bind: []any{
			srv,
			files.New(core),
			content.New(core),
			players.New(core),
			opsH,
			playit.New(core),
			system.New(core),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}

func dataRoot() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir, _ = os.UserHomeDir()
	}
	return filepath.Join(dir, "Minego")
}
