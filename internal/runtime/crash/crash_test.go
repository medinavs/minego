package crash

import (
	"testing"

	"minego/internal/core"
)

func TestDiagnose(t *testing.T) {
	lines := func(texts ...string) []core.LogLine {
		out := make([]core.LogLine, len(texts))
		for i, t := range texts {
			out[i] = core.LogLine{Text: t}
		}
		return out
	}

	cases := []struct {
		name  string
		lines []core.LogLine
		want  string // expected first cause, "" for none
	}{
		{"java version", lines("Error: LinkageError", "java.lang.UnsupportedClassVersionError: net/minecraft/Main"), "Wrong Java version"},
		{"oom", lines("java.lang.OutOfMemoryError: Java heap space"), "Out of memory"},
		{"port", lines("[Server] Failed to bind to port!", "Perhaps a server is already running?"), "Port already in use"},
		{"eula", lines("You need to agree to the EULA in order to run the server."), "EULA not accepted"},
		{"clean", lines("Starting minecraft server", "Done (12.3s)!"), ""},
	}
	for _, c := range cases {
		got := Diagnose(c.lines)
		if c.want == "" {
			if len(got) != 0 {
				t.Errorf("%s: expected no diagnosis, got %v", c.name, got)
			}
			continue
		}
		if len(got) == 0 || got[0].Cause != c.want {
			t.Errorf("%s: got %v, want cause %q", c.name, got, c.want)
		}
	}
}

func TestDiagnoseDeduplicates(t *testing.T) {
	lines := []core.LogLine{
		{Text: "java.lang.OutOfMemoryError: heap"},
		{Text: "java.lang.OutOfMemoryError: again"},
	}
	if got := Diagnose(lines); len(got) != 1 {
		t.Errorf("expected 1 deduped diagnosis, got %d", len(got))
	}
}
