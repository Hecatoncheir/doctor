package host

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var connectorPattern = regexp.MustCompile("^[A-Za-z0-9._-]{1,80}$")

func waylandModes(ctx context.Context) (string, []string) {
	data, err := run(ctx, "busctl", "--user", "--auto-start=no", "--json=short", "call", "org.gnome.Mutter.DisplayConfig", "/org/gnome/Mutter/DisplayConfig", "org.gnome.Mutter.DisplayConfig", "GetCurrentState")
	if err == nil {
		if modes := mutterModes(data); len(modes) > 0 {
			return "Wayland · Mutter", modes
		}
	}
	data, err = run(ctx, "wlr-randr")
	if err == nil {
		return "Wayland · wlroots", wlrootsModes(string(data))
	}
	return "", nil
}

// В ответе Mutter есть также серийные номера. Читаем только разъём и активный режим.
func mutterModes(raw []byte) []string {
	var reply struct {
		Data []json.RawMessage `json:"data"`
	}
	if json.Unmarshal(raw, &reply) != nil || len(reply.Data) < 2 {
		return nil
	}
	var monitors [][]json.RawMessage
	if json.Unmarshal(reply.Data[1], &monitors) != nil {
		return nil
	}
	var out []string
	for _, monitor := range monitors {
		if len(monitor) < 2 {
			return nil
		}
		var identity []string
		var modes [][]json.RawMessage
		if json.Unmarshal(monitor[0], &identity) != nil || len(identity) == 0 || !connectorPattern.MatchString(identity[0]) || json.Unmarshal(monitor[1], &modes) != nil {
			return nil
		}
		if mode := currentMode(modes); mode != "" {
			out = append(out, identity[0]+" · "+mode)
		}
	}
	return out
}

func currentMode(modes [][]json.RawMessage) string {
	for _, fields := range modes {
		if len(fields) != 7 {
			continue
		}
		var props map[string]json.RawMessage
		var current struct {
			Data bool `json:"data"`
		}
		if json.Unmarshal(fields[6], &props) != nil || json.Unmarshal(props["is-current"], &current) != nil || !current.Data {
			continue
		}
		var w, h int
		var hz float64
		if json.Unmarshal(fields[1], &w) != nil || json.Unmarshal(fields[2], &h) != nil || json.Unmarshal(fields[3], &hz) != nil || w <= 0 || h <= 0 || hz <= 0 {
			continue
		}
		return fmt.Sprintf("%dx%d · %.2f Hz", w, h, hz)
	}
	return ""
}

var wlrootsMode = regexp.MustCompile(`^([0-9]+)x([0-9]+) (?:px,? )?([0-9]+(?:[.][0-9]+)?) Hz .*\bcurrent\b`)

func wlrootsModes(raw string) []string {
	var name string
	var out []string
	for line := range strings.Lines(raw) {
		if len(strings.TrimSpace(line)) == 0 {
			continue
		}
		if line[0] != ' ' && line[0] != '\t' {
			name = strings.Fields(line)[0]
			continue
		}
		if !connectorPattern.MatchString(name) {
			continue
		}
		m := wlrootsMode.FindStringSubmatch(strings.TrimSpace(line))
		if m != nil {
			out = append(out, name+" · "+m[1]+"x"+m[2]+" · "+m[3]+" Hz")
			name = ""
		}
	}
	return out
}
