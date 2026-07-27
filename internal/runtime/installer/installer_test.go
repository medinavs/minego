package installer

import "testing"

func TestNeoforgePrefix(t *testing.T) {
	ok := map[string]string{
		"1.21.1": "21.1.",
		"1.21":   "21.0.",
		"1.20.4": "20.4.",
		"1.20.2": "20.2.",
	}
	for mc, want := range ok {
		got, err := neoforgePrefix(mc)
		if err != nil || got != want {
			t.Errorf("neoforgePrefix(%q) = %q, %v; want %q", mc, got, err, want)
		}
	}
	for _, bad := range []string{"2.0", "abc", ""} {
		if _, err := neoforgePrefix(bad); err == nil {
			t.Errorf("neoforgePrefix(%q) should error", bad)
		}
	}
}

func TestLatestWithPrefix(t *testing.T) {
	// maven-metadata is ascending; must pick the last match, and "1.21.1-" must
	// not match "1.21.11-".
	versions := []string{"1.21.1-52.1.10", "1.21.11-61.0.1", "1.21.1-52.1.16", "1.21.10-60.1.12"}
	if got := latestWithPrefix(versions, "1.21.1-"); got != "1.21.1-52.1.16" {
		t.Errorf("latestWithPrefix = %q, want 1.21.1-52.1.16", got)
	}
	if got := latestWithPrefix(versions, "1.99-"); got != "" {
		t.Errorf("latestWithPrefix no-match = %q, want empty", got)
	}
}
