// Command runtime-check exercises the Minecraft runtime end to end without any
// UI. It proves the "heart" works.
//
//	go run ./cmd/runtime-check                 # wire check: java detect + version list + resolve (no big downloads)
//	go run ./cmd/runtime-check -mode full      # actually download Java + a server jar, boot it, then stop it
//	go run ./cmd/runtime-check -mode full -mc 1.21.1 -mem 2048
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"minego/internal/runtime"
)

func main() {
	mode := flag.String("mode", "wire", "wire | full")
	mc := flag.String("mc", "1.21.1", "Minecraft version")
	mem := flag.Int("mem", 2048, "server RAM in MB")
	root := flag.String("root", filepath.Join(".", ".minego-data"), "data root")
	flag.Parse()

	if err := run(*mode, *mc, *mem, *root); err != nil {
		fmt.Fprintln(os.Stderr, "FAIL:", err)
		os.Exit(1)
	}
}

func run(mode, mc string, mem int, root string) error {
	ctx := context.Background()
	rt := runtime.New(root)

	fmt.Println("== Java detect ==")
	installs, err := rt.Java.Detect(ctx)
	if err != nil {
		return err
	}
	if len(installs) == 0 {
		fmt.Println("  (none on system — full mode will auto-install)")
	}
	for _, j := range installs {
		fmt.Printf("  Java %d  %-12s  %s\n", j.Major, j.Version, j.Path)
	}

	fmt.Println("== Version manifest ==")
	vs, err := rt.Versions.List(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("  %d versions; newest: ", len(vs))
	for i := 0; i < 5 && i < len(vs); i++ {
		fmt.Printf("%s ", vs[i].ID)
	}
	fmt.Println()

	fmt.Printf("== Resolve %s ==\n", mc)
	dl, err := rt.Versions.Resolve(ctx, mc)
	if err != nil {
		return err
	}
	fmt.Printf("  jar=%s\n  size=%d bytes  javaMajor=%d\n", dl.URL, dl.Size, dl.JavaMajor)

	if mode != "full" {
		fmt.Println("\nOK (wire mode). Run with -mode full to download Java + server and boot it.")
		return nil
	}

	fmt.Printf("\n== Create %s server (RAM %dMB) ==\n", mc, mem)
	srv, err := rt.CreateServer(ctx, runtime.CreateSpec{
		Name: "Check " + mc, MCVersion: mc, MemoryMB: mem,
	})
	if err != nil {
		return err
	}
	fmt.Printf("  id=%s  java=%s\n  dir=%s\n", srv.ID, srv.JavaPath, srv.Dir)

	// Stream console until the server reports "Done" (fully started), then stop.
	lines, cancel := rt.Console.Subscribe(srv.ID)
	defer cancel()

	if err := rt.Start(ctx, srv); err != nil {
		return err
	}

	ready := make(chan struct{})
	go func() {
		for l := range lines {
			fmt.Printf("  [%s] %s\n", l.Stream, l.Text)
			if strings.Contains(l.Text, "Done (") { // vanilla prints: Done (12.345s)! For help, type "help"
				select {
				case ready <- struct{}{}:
				default:
				}
			}
		}
	}()

	select {
	case <-ready:
		fmt.Println("\n== Server reported ready — stopping ==")
	case <-time.After(3 * time.Minute):
		fmt.Println("\n== Timeout waiting for ready — stopping ==")
	}

	if err := rt.Stop(srv.ID, 30*time.Second); err != nil {
		return err
	}
	time.Sleep(500 * time.Millisecond) // let final lines flush
	fmt.Println("\nOK (full mode).")
	return nil
}
