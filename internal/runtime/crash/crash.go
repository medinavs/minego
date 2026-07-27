// Package crash inspects recent console output after an abnormal exit and
// suggests likely fixes. It is pure (no I/O), so it is easy to test and reuse.
package crash

import (
	"strings"

	"minego/internal/core"
)

// Diagnosis is a suspected cause and a suggested fix.
type Diagnosis struct {
	Cause      string `json:"cause"`
	Suggestion string `json:"suggestion"`
	Evidence   string `json:"evidence"` // the log line that matched
}

// rule maps a substring signature to a human explanation.
type rule struct {
	needle     string
	cause      string
	suggestion string
}

// rules are checked in order; the first match wins. Signatures are lowercased.
var rules = []rule{
	{"unsupportedclassversionerror", "Wrong Java version", "This build needs a newer Java. Recreate the server so Minego installs the required Java version, or update Minecraft."},
	{"has been compiled by a more recent version of the java runtime", "Wrong Java version", "The server needs a newer Java than is being used."},
	{"outofmemoryerror", "Out of memory", "Increase the server's RAM in its settings and restart."},
	{"java.lang.outofmemory", "Out of memory", "Increase the server's RAM in its settings and restart."},
	{"failed to bind to port", "Port already in use", "Another program (or another server) is using this port. Change server-port in Properties or stop the other server."},
	{"address already in use", "Port already in use", "Change server-port in Properties, or stop whatever is using the port."},
	{"you need to agree to the eula", "EULA not accepted", "Accept the Minecraft EULA (Minego normally does this automatically — try recreating the server)."},
	{"eula.txt", "EULA not accepted", "Set eula=true in eula.txt (Minego usually does this automatically)."},
	{"missing or unsupported mandatory dependencies", "Missing mod dependency", "Install the required dependency mods, then restart."},
	{"incompatible mod set", "Incompatible mods", "Remove or update the conflicting mods listed above, then restart."},
	{"caused by: java.lang.classnotfoundexception", "Missing dependency", "A required library/mod is missing. Reinstall the mod and its dependencies."},
	{"there is insufficient memory for the java runtime", "Not enough system RAM", "Lower the server's RAM allocation to fit your machine's available memory."},
}

// Diagnose scans lines (typically the console history tail) for known failure
// signatures. Returns nil if nothing matched.
func Diagnose(lines []core.LogLine) []Diagnosis {
	var out []Diagnosis
	seen := map[string]bool{}
	for _, l := range lines {
		low := strings.ToLower(l.Text)
		for _, r := range rules {
			if strings.Contains(low, r.needle) && !seen[r.cause] {
				seen[r.cause] = true
				out = append(out, Diagnosis{Cause: r.cause, Suggestion: r.suggestion, Evidence: strings.TrimSpace(l.Text)})
			}
		}
	}
	return out
}
