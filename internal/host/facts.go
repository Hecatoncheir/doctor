package host

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

type System struct {
	OS, Arch, Distro string
	NVMe             bool
}

func Detect() System {
	s := System{OS: runtime.GOOS, Arch: runtime.GOARCH}
	if s.OS == "linux" {
		data, _ := os.ReadFile("/etc/os-release")
		for line := range strings.Lines(string(data)) {
			if id, ok := strings.CutPrefix(line, "ID="); ok {
				s.Distro = strings.Trim(strings.TrimSpace(id), "\"'")
			}
		}
		devices, _ := filepath.Glob("/sys/class/nvme/nvme*")
		s.NVMe = len(devices) > 0
	}
	return s
}

func (s System) Applies(m p.Manifest) bool {
	if len(m.Platforms) > 0 && !slices.Contains(m.Platforms, s.OS) && !(s.Distro != "" && slices.Contains(m.Platforms, s.Distro)) {
		return false
	}
	return !slices.Contains(m.Requires, "storage.nvme") || s.NVMe
}

func Known(name string) bool {
	switch name {
	case "storage.space", "system.memory", "system.failed", "storage.nvme", "packages.arch", "hardware.temperatures":
		return true
	}
	return false
}

func (s System) Input(ctx context.Context, m p.Manifest) (p.Input, error) {
	input := p.Input{OS: s.OS, Arch: s.Arch, Distro: s.Distro, Facts: map[string]json.RawMessage{}}
	for _, name := range m.Requires {
		if _, ok := input.Facts[name]; ok {
			continue
		}
		value, err := s.read(ctx, name)
		if err != nil {
			return input, fmt.Errorf("%s: %w", name, err)
		}
		data, err := json.Marshal(value)
		if err != nil {
			return input, err
		}
		input.Facts[name] = data
	}
	return input, nil
}

func (s System) read(ctx context.Context, name string) (any, error) {
	if name == "storage.space" {
		return space()
	}
	if s.OS != "linux" {
		return nil, fmt.Errorf("для этой ОС нет источника данных")
	}
	switch name {
	case "system.memory":
		return memory()
	case "system.failed":
		return services(ctx)
	case "hardware.temperatures":
		return temperatures(ctx)
	case "storage.nvme":
		data, err := run(ctx, "nvme", "list", "-o", "json")
		return json.RawMessage(data), err
	case "packages.arch":
		if s.Distro == "arch" {
			return packages(ctx)
		}
	}
	return nil, fmt.Errorf("источник недоступен")
}

func memory() (any, error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return nil, err
	}
	var c p.Capacity
	for line := range strings.Lines(string(data)) {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		n, _ := strconv.ParseUint(f[1], 10, 64)
		switch f[0] {
		case "MemTotal:":
			c.Total = n * 1024
		case "MemAvailable:":
			c.Available = n * 1024
		}
	}
	return c, nil
}

func run(ctx context.Context, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = time.Second
	data, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return data, nil
}

func services(ctx context.Context) (any, error) {
	out, err := run(ctx, "systemctl", "list-units", "--failed", "--type=service", "--no-legend", "--no-pager", "--plain", "--full")
	if err != nil {
		return nil, err
	}
	names := []string{}
	for line := range strings.Lines(string(out)) {
		if f := strings.Fields(line); len(f) > 0 {
			names = append(names, f[0])
		}
	}
	return names, nil
}

func packages(ctx context.Context) (any, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pacman", "-Dk")
	if err := cmd.Run(); err != nil && (cmd.ProcessState == nil || cmd.ProcessState.ExitCode() < 0) {
		return nil, err
	}
	a := p.ArchPackages{Code: cmd.ProcessState.ExitCode()}
	if out, err := run(ctx, "yay", "--version"); err == nil {
		a.Yay = strings.TrimSpace(string(out))
	}
	return a, nil
}

func temperatures(ctx context.Context) (any, error) {
	data, err := run(ctx, "sensors", "-j")
	if err != nil {
		return nil, err
	}
	var chips map[string]map[string]json.RawMessage
	if err := json.Unmarshal(data, &chips); err != nil {
		return nil, err
	}
	var values []float64
	for _, chip := range chips {
		for _, sensor := range chip {
			if !bytes.HasPrefix(sensor, []byte("{")) {
				continue
			}
			var fields map[string]float64
			if json.Unmarshal(sensor, &fields) != nil {
				continue
			}
			for key, v := range fields {
				if strings.HasPrefix(key, "temp") && strings.HasSuffix(key, "_input") {
					values = append(values, v)
				}
			}
		}
	}
	return values, nil
}
