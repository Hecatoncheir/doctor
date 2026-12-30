package host

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"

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

func displays(ctx context.Context) p.Displays {
	if os.Getenv("DISPLAY") != "" {
		out, err := run(ctx, "xrandr", "--current")
		if modes := activeModes(string(out)); err == nil && len(modes) > 0 {
			src := "XRandR"
			if sessionType() == "wayland" {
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
				modes = append(modes, name+" · "+f[0]+" · "+strings.TrimRight(rate, "*+")+" Hz")
				name = ""
				break
			}
		}
	}
	return modes
}

func vulkan(ctx context.Context) p.Vulkan {
	v := p.Vulkan{ICDs: []string{}, Devices: []string{}}
	for _, dir := range []string{"/etc/vulkan/icd.d", "/usr/share/vulkan/icd.d"} {
		files, _ := filepath.Glob(dir + "/*.json")
		for _, path := range files {
			v.ICDs = append(v.ICDs, filepath.Base(path))
		}
	}
	if data, err := run(ctx, "vulkaninfo", "--summary"); err == nil {
		v.Devices = fieldValues(string(data), "deviceName")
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
