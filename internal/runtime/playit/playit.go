// Package playit manages the playit.gg agent (v0.15.x CLI): downloading the
// binary, the one-time account claim/auth flow, per-server tunnel creation, and
// supervising the agent process that carries traffic.
//
// The v0.15 agent is a single scriptable binary (unlike v1.x which splits into a
// daemon + IPC frontend). Its stdout is wrapped in ANSI escapes which we strip.
package playit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"minego/internal/core"
	"minego/internal/progress"
	"minego/internal/sysproc"
)

const agentVersion = "v0.15.26"

// Manager implements core.PlayitManager.
type Manager struct {
	root string
	http *http.Client

	mu   sync.Mutex
	code string    // pending claim code between StartClaim and CompleteClaim
	cmd  *exec.Cmd // running agent process, nil when stopped
}

func New(root string) *Manager {
	return &Manager{root: root, http: &http.Client{Timeout: 10 * time.Minute}}
}

func (m *Manager) dir() string        { return filepath.Join(m.root, "playit") }
func (m *Manager) binPath() string    { return filepath.Join(m.dir(), binaryName()) }
func (m *Manager) secretPath() string { return filepath.Join(m.dir(), "secret") }

func binaryName() string {
	if runtime.GOOS == "windows" {
		return "playit.exe"
	}
	return "playit"
}

func assetName() (string, error) {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "windows/amd64":
		return "playit-windows-x86_64-signed.exe", nil
	case "linux/amd64":
		return "playit-linux-amd64", nil
	case "linux/arm64":
		return "playit-linux-aarch64", nil
	case "darwin/amd64":
		return "playit-darwin-intel", nil
	case "darwin/arm64":
		return "playit-darwin-aarch64", nil
	}
	return "", fmt.Errorf("no playit binary for %s/%s", runtime.GOOS, runtime.GOARCH)
}

// Status reports what the UI needs to decide which action to offer next.
func (m *Manager) Status(ctx context.Context) core.PlayitStatus {
	m.mu.Lock()
	running := m.cmd != nil
	m.mu.Unlock()
	fi, err := os.Stat(m.secretPath())
	return core.PlayitStatus{
		Installed: fileExists(m.binPath()),
		Authed:    err == nil && fi.Size() > 0,
		Running:   running,
	}
}

// Ensure downloads the agent binary if it is not already present.
func (m *Manager) Ensure(ctx context.Context) error {
	if fileExists(m.binPath()) {
		return nil
	}
	asset, err := assetName()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(m.dir(), 0o755); err != nil {
		return err
	}
	url := "https://github.com/playit-cloud/playit-agent/releases/download/" + agentVersion + "/" + asset
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := m.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download playit: %s", resp.Status)
	}
	f, err := os.OpenFile(m.binPath(), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	defer f.Close()
	job := progress.Start("playit.gg agent")
	job.SetTotal(resp.ContentLength)
	if _, err = io.Copy(io.MultiWriter(f, job), resp.Body); err != nil {
		job.Fail(err)
		return err
	}
	job.Done()
	return nil
}

// StartClaim ensures the binary, generates a claim code, and returns the URL the
// user must open to approve linking this agent to their playit.gg account.
func (m *Manager) StartClaim(ctx context.Context) (string, error) {
	if err := m.Ensure(ctx); err != nil {
		return "", err
	}
	code, err := m.run(ctx, "claim", "generate")
	if err != nil {
		return "", fmt.Errorf("generate claim: %w", err)
	}
	code = strings.TrimSpace(code)
	m.mu.Lock()
	m.code = code
	m.mu.Unlock()

	url, err := m.run(ctx, "claim", "url", code, "--name", "Minego", "--type", "self-managed")
	if err != nil {
		return "", fmt.Errorf("claim url: %w", err)
	}
	return strings.TrimSpace(url), nil
}

// CompleteClaim blocks until the user approves the claim (up to 5 min), then
// stores the returned secret key. Call after StartClaim.
func (m *Manager) CompleteClaim(ctx context.Context) error {
	m.mu.Lock()
	code := m.code
	m.mu.Unlock()
	if code == "" {
		return fmt.Errorf("no pending claim; call StartClaim first")
	}
	// playit prints via a UI abstraction that can wrap the value in terminal
	// control chars and interleave log lines, so capture everything and pull out
	// the secret token (a long hex string) rather than trusting a single stream.
	out, err := m.runCombined(ctx, "claim", "exchange", code, "--wait", "300")
	if err != nil {
		return fmt.Errorf("exchange claim (did you approve in the browser?): %w", err)
	}
	secret := longestHex(out)
	if len(secret) < 16 {
		return fmt.Errorf("playit returned an unexpected secret; try connecting again")
	}
	return os.WriteFile(m.secretPath(), []byte(secret), 0o600)
}

// ErrNoTunnel means the account has no tunnel yet. Creating one programmatically
// is no longer possible with the v0.15 CLI (playit's API now requires a
// description field the CLI can't send: TunnelTypeRequiresDescription), and v1.x
// dropped scriptable subcommands. So the user must create one tunnel once on the
// web dashboard; the running agent then serves it.
var ErrNoTunnel = errors.New("no playit tunnel")

// PrepareTunnel ensures the agent is running (so it connects and shows online),
// then returns the address of an existing tunnel. It no longer creates tunnels
// (see ErrNoTunnel).
//
// ponytail: tunnels list has no name column, so with multiple tunnels this picks
// the first tcp one. Fine for the common single-server-online case; key tunnels
// by id in the DB when multi-server sharing lands.
func (m *Manager) PrepareTunnel(ctx context.Context, name string) (string, error) {
	if !m.Status(ctx).Authed {
		return "", fmt.Errorf("playit is not connected; connect your account first")
	}
	// Bring the agent online first — this is what registers it with playit.gg.
	if err := m.Start(ctx); err != nil {
		return "", err
	}
	out, err := m.runSecret(ctx, "tunnels", "list")
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "secret") {
			_ = os.Remove(m.secretPath())
			return "", fmt.Errorf("playit login was invalid — please reconnect your account")
		}
		return "", fmt.Errorf("list tunnels: %w", err)
	}
	addr := parseTunnelAddress(out)
	if addr == "" {
		return "", ErrNoTunnel
	}
	return addr, nil
}

// Start supervises the agent process, which connects to playit.gg and carries
// traffic for all tunnels. Its output is logged to playit/agent.log; if it dies
// on startup the log tail is returned so the reason is visible.
func (m *Manager) Start(ctx context.Context) error {
	if !m.Status(ctx).Authed {
		return fmt.Errorf("playit is not connected")
	}
	m.mu.Lock()
	if m.cmd != nil {
		m.mu.Unlock()
		return nil
	}
	logPath := filepath.Join(m.dir(), "agent.log")
	logFile, _ := os.Create(logPath)
	cmd := exec.Command(m.binPath(), "--secret_path", m.secretPath(), "-s", "start")
	sysproc.Hide(cmd)
	if logFile != nil {
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	}
	if err := cmd.Start(); err != nil {
		if logFile != nil {
			logFile.Close()
		}
		m.mu.Unlock()
		return err
	}
	m.cmd = cmd
	m.mu.Unlock()

	go func() {
		_ = cmd.Wait()
		if logFile != nil {
			logFile.Close()
		}
		m.mu.Lock()
		if m.cmd == cmd {
			m.cmd = nil
		}
		m.mu.Unlock()
	}()

	// If the agent exits within a couple seconds it never came online — surface
	// the reason from the log instead of silently reporting "enabled".
	time.Sleep(2 * time.Second)
	m.mu.Lock()
	alive := m.cmd == cmd
	m.mu.Unlock()
	if !alive {
		if t := tail(logPath, 500); t != "" {
			return fmt.Errorf("playit agent stopped on startup: %s", t)
		}
		return fmt.Errorf("playit agent stopped on startup (see %s)", logPath)
	}
	return nil
}

// tail returns the last n bytes of a file (best effort), for surfacing log tails.
func tail(path string, n int) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	if len(b) > n {
		b = b[len(b)-n:]
	}
	return strings.TrimSpace(stripANSI(string(b)))
}

// Stop terminates the agent process.
func (m *Manager) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cmd == nil || m.cmd.Process == nil {
		return nil
	}
	err := m.cmd.Process.Kill()
	m.cmd = nil
	return err
}

// --- helpers ---

// run executes the agent, returning ONLY stdout (the parsable result). stderr
// carries the agent's log lines — mixing it into stdout via CombinedOutput
// corrupted the stored secret (MalformedSecret). On failure the error carries
// stderr (or stdout as a fallback) so the real message surfaces.
func (m *Manager) run(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, m.binPath(), args...)
	sysproc.Hide(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	out := stripANSI(stdout.String())
	if err != nil {
		msg := strings.TrimSpace(stripANSI(stderr.String()))
		if msg == "" {
			msg = strings.TrimSpace(out)
		}
		if msg != "" {
			return out, fmt.Errorf("%w: %s", err, msg)
		}
	}
	return out, err
}

func (m *Manager) runSecret(ctx context.Context, args ...string) (string, error) {
	full := append([]string{"--secret_path", m.secretPath()}, args...)
	return m.run(ctx, full...)
}

// runCombined merges stdout+stderr (stripped). Used when the wanted value may be
// on either stream (e.g. the claim secret via playit's UI abstraction).
func (m *Manager) runCombined(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, m.binPath(), args...)
	sysproc.Hide(cmd)
	out, err := cmd.CombinedOutput()
	return stripANSI(string(out)), err
}

// ansiRe strips CSI sequences (\x1b[...m) and single-char escapes (\x1b8 etc).
var ansiRe = regexp.MustCompile("\x1b(\\[[0-9;?]*[a-zA-Z]|[0-9=>78])")

func stripANSI(s string) string { return ansiRe.ReplaceAllString(s, "") }

// hexRunRe matches a run of hex chars; the playit secret is the longest one in
// the exchange output (claim codes are only 10 chars, so 16+ is the secret).
var hexRunRe = regexp.MustCompile(`[0-9a-fA-F]{16,}`)

// longestHex returns the longest hexadecimal token in s.
func longestHex(s string) string {
	best := ""
	for _, m := range hexRunRe.FindAllString(s, -1) {
		if len(m) > len(best) {
			best = m
		}
	}
	return best
}

// parseTunnelAddress reads `tunnels list` output whose lines are
// "[tunnel-id] [port-type] [port-count] [public-address]" and returns the first
// public address (last field), preferring tcp lines.
func parseTunnelAddress(out string) string {
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) >= 4 && (f[1] == "tcp" || f[1] == "both") {
			return f[len(f)-1]
		}
	}
	// fall back to any 4-field line
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) >= 4 {
			return f[len(f)-1]
		}
	}
	return ""
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }
