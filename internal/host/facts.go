package host

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/internal/workstation"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

type System struct {
	OS, Arch, Distro  string
	NVMe, SATA, Btrfs bool
}

func Detect() System {
	s := System{OS: runtime.GOOS, Arch: runtime.GOARCH}
	if s.OS == "windows" || s.OS == "darwin" {
		s.Distro = s.OS
	}
	if s.OS == "linux" {
		data, _ := os.ReadFile("/etc/os-release")
		for line := range strings.Lines(string(data)) {
			if id, ok := strings.CutPrefix(line, "ID="); ok {
				s.Distro = strings.Trim(strings.TrimSpace(id), "\"'")
			}
		}
		devices, _ := filepath.Glob("/sys/class/nvme/nvme*")
		s.NVMe = len(devices) > 0
		s.SATA = len(ataDevices("/sys/block")) > 0
		dirs, _ := btrfsMounts()
		s.Btrfs = len(dirs) > 0
	}
	return s
}

func (s System) Applies(m p.Manifest) bool {
	if len(m.Platforms) > 0 && !slices.Contains(m.Platforms, s.OS) && !(s.Distro != "" && slices.Contains(m.Platforms, s.Distro)) {
		return false
	}
	if !s.Btrfs && (slices.Contains(m.Requires, "storage.btrfs") || slices.Contains(m.Requires, "storage.snapshots")) {
		return false
	}
	if !s.SATA && slices.Contains(m.Requires, "storage.smart") {
		return false
	}
	return s.NVMe || (!slices.Contains(m.Requires, "storage.nvme") && !slices.Contains(m.Requires, "storage.nvme.smart"))
}

func Known(name string) bool {
	if workstation.Known(name) {
		return true
	}
	switch name {
	case "security.secureboot", "security.tpm", "security.firewall", "security.autoupdates", "security.encryption", "security.lsm", "security.audit", "security.certificates", "security.backups":
		return true
	case "hardware.usb.events", "audio.errors", "hardware.fans", "hardware.cooling", "hardware.board", "hardware.pcie", "hardware.bluetooth", "hardware.usb", "audio.pipewire", "hardware.firmware", "power.battery", "power.peripherals", "power.profile":
		return true
	case "network.interfaces", "network.gateway", "network.dns", "network.internet", "network.latency", "network.traffic", "network.wifi", "network.vpn", "network.proxy", "network.mtu", "network.ipv6":
		return true
	case "arch.kernel", "arch.dkms", "arch.initramfs", "arch.reboot", "arch.pacnew", "arch.aur", "arch.foreign", "arch.updates", "arch.orphans", "arch.cache", "arch.ignored", "arch.rebuild", "arch.integrity", "arch.mirrors", "arch.keyring":
		return true
	case "system.kernel", "system.journal", "system.watchdog", "system.coredumps", "system.services.user", "system.timers", "system.time", "system.restart", "system.zombies", "system.limits", "system.boot", "system.boot.slow":
		return true
	case "memory.swap", "memory.zram", "memory.oom", "memory.ecc", "memory.modules", "memory.growth":
		return true
	case "storage.deleted", "storage.large", "storage.btrfs", "storage.snapshots", "storage.fstab", "storage.errors", "storage.smart", "storage.trim", "storage.mounts", "storage.io",
		"gpu.devices", "gpu.telemetry", "gpu.processes",
		"graphics.events", "graphics.display", "graphics.displays", "graphics.session", "graphics.opengl", "graphics.vulkan":
		return true
	case "cpu.frequency", "cpu.governor", "cpu.microcode", "cpu.throttling", "system.processes", "cpu.usage", "cpu.load", "system.pressure", "storage.space", "system.memory", "system.failed", "storage.nvme", "packages.arch", "hardware.temperatures", "hardware.sensors", "storage.nvme.smart":
		return true
	}
	return false
}

// Sample разделяется между параллельными проверками одного отчёта.
type Sample struct {
	network                                              netSample
	eventsOnce                                           sync.Once
	events                                               eventGroups
	eventsErr                                            error
	mounts                                               []p.Mount
	mountErr                                             error
	mountOnce, gpuOnce, journalOnce, memOnce, growthOnce sync.Once
	growth                                               p.Growth
	growthErr                                            error
	System
	gpus       *gpuSnapshot
	journal    *kernelEvents
	History    *RSSHistory
	Thermal    *ThermalHistory
	sensorOnce sync.Once
	sensors    []facts.Temperature
	sensorErr  error
	mem        map[string]uint64
}

// Фоновый обход нельзя разрешить, просто объявив дешёвый модуль.
func ValidateSource(m p.Manifest, name string) error {
	if !Known(name) {
		return fmt.Errorf("%s запрашивает неизвестный источник %q", m.ID, name)
	}
	switch name {
	case "ai.ollama", "security.audit", "arch.aur", "arch.updates", "arch.mirrors", "network.dns", "network.internet", "network.latency":
		if m.Execution == nil || !m.Execution.Network {
			return fmt.Errorf("%s требует разрешения сети", name)
		}
	}
	if (workstation.Heavy(name) || name == "storage.large" || name == "arch.integrity" || name == "arch.rebuild") && (m.Execution == nil || m.Execution.Cost != "heavy") {
		return fmt.Errorf("%s требует явного запуска heavy", name)
	}
	return nil
}

func (s *Sample) Input(ctx context.Context, m p.Manifest) (p.Input, error) {
	input := p.Input{OS: s.OS, Arch: s.Arch, Distro: s.Distro, Facts: map[string]json.RawMessage{}}
	for _, name := range m.Requires {
		if _, ok := input.Facts[name]; ok {
			continue
		}
		if err := ValidateSource(m, name); err != nil {
			return input, err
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

func (s *Sample) read(ctx context.Context, name string) (any, error) {
	if name == "storage.space" {
		return space()
	}
	if s.OS != "linux" {
		return platformFact(ctx, s.OS, name)
	}
	if workstation.Known(name) {
		return workstation.Read(ctx, name)
	}
	if strings.HasPrefix(name, "security.") {
		return security(ctx, name)
	}
	if strings.HasPrefix(name, "network.") {
		return s.network.read(ctx, name)
	}
	if strings.HasPrefix(name, "arch.") && s.Distro == "arch" {
		return archSource(ctx, name)
	}
	switch name {
	case "storage.deleted":
		return deletedFiles(ctx)
	case "storage.large":
		return largeDirs(ctx)
	case "storage.btrfs":
		return btrfsReport(ctx, readBtrfs)
	case "storage.snapshots":
		return btrfsReport(ctx, readSnapshots)
	case "storage.smart":
		return ataHealth(ctx), nil
	case "storage.trim":
		return trimStatus(ctx)
	case "storage.mounts":
		s.mountOnce.Do(func() { s.mounts, s.mountErr = LocalMounts() })
		return s.mounts, s.mountErr
	case "storage.io":
		return diskSample(ctx)
	case "gpu.devices", "gpu.telemetry", "gpu.processes":
		s.gpuOnce.Do(func() {
			if s.gpus == nil {
				s.gpus = collectGPUs(ctx, "/sys/bus/pci/devices")
			}
		})
		switch name {
		case "gpu.devices":
			return s.gpus.devices, nil
		case "gpu.processes":
			return s.gpus.processes, nil
		default:
			return s.gpus.readings, nil
		}
	case "hardware.pcie", "graphics.events", "storage.errors", "memory.oom", "system.kernel", "system.watchdog", "hardware.usb.events":
		s.journalOnce.Do(func() { s.journal = readEvents(ctx) })
		if name == "hardware.pcie" {
			return pciReport("/sys/bus/pci/devices", s.journal.pci, s.journal.err)
		}
		if name == "memory.oom" {
			return p.OOM{Kills: vmCounters()["oom_kill"], Recent: s.journal.oom}, nil
		}
		if name == "storage.errors" {
			return s.journal.storage, nil
		}
		if name == "graphics.events" {
			return s.journal.graphics, nil
		}
		if name == "system.kernel" && s.journal.err == nil {
			s.journal.comparison.Do(func() { s.journal.compared = compareBoots(ctx, s.journal.groups, bootEvents) })
			return s.journal.compared, nil
		}
		return s.journal.groups[name], s.journal.err
	case "storage.fstab":
		return fstab()
	case "graphics.session":
		return graphicsSession(ctx), nil
	case "graphics.display":
		return map[string]bool{"x11": os.Getenv("DISPLAY") != "", "wayland": os.Getenv("WAYLAND_DISPLAY") != ""}, nil
	case "graphics.displays":
		return displays(ctx), nil
	case "graphics.opengl":
		if os.Getenv("DISPLAY") == "" {
			return []string{}, nil
		}
		out, err := run(ctx, "glxinfo", "-B")
		if err != nil {
			return []string{}, nil
		}
		return fieldValues(string(out), "OpenGL renderer string:"), nil
	case "graphics.vulkan":
		return vulkan(ctx), nil
	case "cpu.frequency":
		return frequencies(), nil
	case "cpu.governor":
		return cpuValues("cpufreq/policy[0-9]*", "scaling_governor"), nil
	case "cpu.microcode":
		return cpuValues("cpu[0-9]*", "microcode/version"), nil
	case "cpu.throttling":
		return cpuValues("cpu[0-9]*", "thermal_throttle/core_throttle_count"), nil
	case "system.processes":
		return processes(ctx)
	case "cpu.usage":
		return cpuUsage(ctx)
	case "cpu.load":
		return loadAverage()
	case "system.pressure":
		return pressure(), nil
	case "system.memory", "memory.swap":
		s.memOnce.Do(func() { s.mem = memInfo(sysValue("/proc", "meminfo")) })
		if name == "memory.swap" {
			return swap(ctx, s.mem)
		}
		return ram(s.mem)
	case "memory.zram":
		return zram("/sys/block")
	case "memory.ecc":
		return ecc(), nil
	case "memory.modules":
		return dimms("/sys/firmware/dmi/entries")
	case "memory.growth":
		if s.History == nil {
			return p.Growth{Processes: []p.RSSSeries{}}, nil
		}
		s.growthOnce.Do(func() { s.growth, s.growthErr = s.History.measure(ctx) })
		return s.growth, s.growthErr
	case "hardware.fans", "hardware.cooling", "hardware.board", "hardware.bluetooth", "hardware.usb", "audio.pipewire", "hardware.firmware", "power.battery", "power.peripherals", "power.profile":
		return devices(ctx, name)
	case "audio.errors", "system.journal", "system.coredumps":
		s.eventsOnce.Do(func() { s.events, s.eventsErr = readSystemEvents(ctx, nil) })
		return s.events[name], s.eventsErr
	case "system.services.user", "system.timers":
		return systemUnits(ctx, name == "system.services.user")
	case "system.time":
		return synchronized(ctx)
	case "system.restart", "system.zombies":
		return processFlags(ctx, "/proc", name == "system.restart")
	case "system.limits":
		return resourceLimits("/proc")
	case "system.boot":
		return bootTimes(ctx)
	case "system.boot.slow":
		return startupUnits(ctx)
	case "system.failed":
		return services(ctx)
	case "hardware.temperatures", "hardware.sensors":
		return s.temperatures(ctx, name)
	case "storage.nvme.smart":
		return nvmeHealth(ctx)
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
