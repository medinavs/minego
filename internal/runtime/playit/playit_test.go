package playit

import "testing"

func TestStripANSI(t *testing.T) {
	// Real shape from `claim generate`: \x1b8 \x1b[0m then the code.
	raw := "\x1b8\x1b[0m44cbc5aafc\n"
	if got := stripANSI(raw); got != "44cbc5aafc\n" {
		t.Errorf("stripANSI = %q, want %q", got, "44cbc5aafc\n")
	}
	if got := stripANSI("\x1b[1;32mhttps://playit.gg/claim/abc\x1b[0m"); got != "https://playit.gg/claim/abc" {
		t.Errorf("stripANSI URL = %q", got)
	}
}

func TestLongestHex(t *testing.T) {
	// Exchange output with log lines, a short claim code, then the real secret.
	out := "2026-01-01 INFO waiting for claim 44cbc5aafc\n" +
		"exchanged ok\n" +
		"a3f19c8b7e2d4056a3f19c8b7e2d4056a3f19c8b7e2d4056a3f19c8b7e2d4056\n"
	got := longestHex(out)
	want := "a3f19c8b7e2d4056a3f19c8b7e2d4056a3f19c8b7e2d4056a3f19c8b7e2d4056"
	if got != want {
		t.Errorf("longestHex = %q, want the 64-char secret", got)
	}
	if longestHex("no hex here at all") != "" {
		t.Error("longestHex should be empty when there is no long hex token")
	}
}

func TestParseTunnelAddress(t *testing.T) {
	// "[tunnel-id] [port-type] [port-count] [public-address]"
	out := "a1b2 tcp 1 minego.playit.gg\nc3d4 udp 1 1.2.3.4:5678\n"
	if got := parseTunnelAddress(out); got != "minego.playit.gg" {
		t.Errorf("parseTunnelAddress prefers tcp: got %q", got)
	}
	if got := parseTunnelAddress("x9 udp 1 5.6.7.8:9999\n"); got != "5.6.7.8:9999" {
		t.Errorf("parseTunnelAddress fallback: got %q", got)
	}
	if got := parseTunnelAddress("no tunnels\n"); got != "" {
		t.Errorf("parseTunnelAddress empty: got %q", got)
	}
}
