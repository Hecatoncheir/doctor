package host

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/facts"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func sessionType() string {
	switch os.Getenv("XDG_SESSION_TYPE") {
	case "wayland", "x11", "tty":
		return os.Getenv("XDG_SESSION_TYPE")
	}
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		return "wayland"
	}
	if os.Getenv("DISPLAY") != "" {
		return "x11"
	}
	return ""
}

// Для MCP без окружения рабочего стола определяем только тип сеанса.
// Дисплей и данные авторизации не заимствуем у других процессов.
func graphicsSession(ctx context.Context) string {
	if kind := sessionType(); kind != "" {
		return kind
	}
	uid := strconv.Itoa(os.Getuid())
	list, err := run(ctx, "loginctl", "show-user", uid, "-p", "Sessions", "--value")
	ids := strings.Fields(string(list))
	if err != nil || len(ids) == 0 {
		return ""
	}
	args := []string{"show-session", "-p", "Type", "-p", "User", "-p", "Remote", "-p", "Active", "-p", "Class", "--"}
	data, err := run(ctx, "loginctl", append(args, ids...)...)
	if err != nil {
		return ""
	}
	return localSession(string(data), uid)
}

func localSession(data, uid string) string {
	var result string
	for block := range strings.SplitSeq(data, "\n\n") {
		props := map[string]string{}
		for line := range strings.Lines(block) {
			key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
			props[key] = value
		}
		if props["User"] != uid || props["Remote"] != "no" || props["Class"] != "user" || props["Active"] != "yes" {
			continue
		}
		kind := props["Type"]
		if kind != "wayland" && kind != "x11" {
			continue
		}
		if result != "" {
			return ""
		}
		result = kind
	}
	return result
}

func displays(ctx context.Context) p.Displays {
	wayland := graphicsSession(ctx) == "wayland"
	if wayland {
		if source, modes := waylandModes(ctx); len(modes) > 0 {
			return p.Displays{Source: source, Outputs: modes}
		}
	}
	if os.Getenv("DISPLAY") != "" {
		out, err := run(ctx, "xrandr", "--current")
		if modes := activeModes(string(out)); err == nil && len(modes) > 0 {
			src := "XRandR"
			if wayland {
				src = "XWayland"
			}
			return p.Displays{Source: src, Outputs: modes}
		}
	}
	d := p.Displays{Source: "DRM", Outputs: []string{}}
	paths, _ := filepath.Glob("/sys/class/drm/card*-*/status")
	for _, path := range paths {
		dir := filepath.Dir(path)
		if sysValue(dir, "status") == "connected" {
			d.Outputs = append(d.Outputs, filepath.Base(dir))
		}
	}
	return d
}

func activeModes(data string) []string {
	var modes []string
	var name string
	for line := range strings.Lines(data) {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		if !strings.HasPrefix(line, " ") {
			name = ""
			if f[1] == "connected" {
				name = f[0]
			}
			continue
		}
		if name == "" {
			continue
		}
		for _, rate := range f[1:] {
			if strings.Contains(rate, "*") {
				mode := name + " · " + f[0]
				value := strings.TrimRight(rate, "*+")
				if hz, err := strconv.ParseFloat(value, 64); err == nil && hz > 0 {
					mode += " · " + value + " Hz"
				}
				modes = append(modes, mode)
				name = ""
				break
			}
		}
	}
	return modes
}

func vulkan(ctx context.Context) facts.Vulkan {
	v := facts.Vulkan{Vulkan: p.Vulkan{ICDs: []string{}, Devices: []string{}}}
	for _, dir := range []string{"/etc/vulkan/icd.d", "/usr/share/vulkan/icd.d"} {
		files, _ := filepath.Glob(dir + "/*.json")
		for _, path := range files {
			v.ICDs = append(v.ICDs, filepath.Base(path))
		}
	}
	if data, err := run(ctx, "vulkaninfo", "--summary"); err == nil {
		v.Devices = fieldValues(string(data), "deviceName")
	} else if errors.Is(err, exec.ErrNotFound) {
		v.Error = "missing"
	} else {
		v.Error = "query"
	}
	return v
}

func fieldValues(data, prefix string) []string {
	values := []string{}
	for line := range strings.Lines(data) {
		tail, ok := strings.CutPrefix(strings.TrimSpace(line), prefix)
		value := strings.TrimLeft(tail, " \t=")
		if ok && value != "" {
			values = append(values, value)
		}
	}
	return values
}

var xidPattern = regexp.MustCompile(`NVRM: Xid[^:]*\([^)]*\):\s*([0-9]+)\b`)

func parseGraphicsEvents(data string) *p.GraphicsEvents {
	v := &p.GraphicsEvents{XID: map[string]int{}}
	for line := range strings.Lines(data) {
		if match := xidPattern.FindStringSubmatch(line); match != nil {
			v.XID[match[1]]++
			continue
		}
		line = strings.ToLower(line)
		if !strings.Contains(line, "drm") && !strings.Contains(line, "amdgpu") && !strings.Contains(line, "i915") && !strings.Contains(line, "nouveau") {
			continue
		}
		switch {
		case strings.Contains(line, "flip") && (strings.Contains(line, "timeout") || strings.Contains(line, "timed out")):
			v.Flip++
		case strings.Contains(line, "*error*"), strings.Contains(line, "gpu hang"), strings.Contains(line, "ring timeout"), strings.Contains(line, "gpu reset"):
			v.Other++
		}
	}
	return v
}
