package files

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Prop is one server.properties entry (order preserved for round-tripping).
type Prop struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// boolKeys / intKeys drive validation on save. Not exhaustive — unknown keys are
// accepted as free text, which is correct for the many optional properties.
var boolKeys = map[string]bool{
	"pvp": true, "hardcore": true, "online-mode": true, "allow-flight": true,
	"spawn-monsters": true, "allow-nether": true, "enable-command-block": true,
	"white-list": true, "spawn-npcs": true, "spawn-animals": true, "force-gamemode": true,
}
var intKeys = map[string]bool{
	"max-players": true, "server-port": true, "view-distance": true,
	"simulation-distance": true, "spawn-protection": true, "max-world-size": true,
}
var enumKeys = map[string][]string{
	"difficulty": {"peaceful", "easy", "normal", "hard"},
	"gamemode":   {"survival", "creative", "adventure", "spectator"},
}

// ReadProperties parses base/server.properties into ordered props.
func ReadProperties(base string) ([]Prop, error) {
	b, err := os.ReadFile(filepath.Join(base, "server.properties"))
	if err != nil {
		if os.IsNotExist(err) {
			return []Prop{}, nil
		}
		return nil, err
	}
	var props []Prop
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimRight(line, "\r")
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		props = append(props, Prop{Key: strings.TrimSpace(k), Value: v})
	}
	return props, nil
}

// WriteProperties validates known-typed keys and writes them back.
func WriteProperties(base string, props []Prop) error {
	for _, p := range props {
		if err := validateProp(p); err != nil {
			return err
		}
	}
	var sb strings.Builder
	sb.WriteString("# Edited via Minego\n")
	for _, p := range props {
		sb.WriteString(p.Key)
		sb.WriteByte('=')
		sb.WriteString(p.Value)
		sb.WriteByte('\n')
	}
	return os.WriteFile(filepath.Join(base, "server.properties"), []byte(sb.String()), 0o644)
}

func validateProp(p Prop) error {
	switch {
	case boolKeys[p.Key]:
		if p.Value != "true" && p.Value != "false" {
			return fmt.Errorf("%s must be true or false", p.Key)
		}
	case intKeys[p.Key]:
		if _, err := strconv.Atoi(p.Value); err != nil {
			return fmt.Errorf("%s must be a number", p.Key)
		}
	default:
		if allowed, ok := enumKeys[p.Key]; ok && p.Value != "" {
			for _, a := range allowed {
				if p.Value == a {
					return nil
				}
			}
			return fmt.Errorf("%s must be one of %s", p.Key, strings.Join(allowed, ", "))
		}
	}
	return nil
}
