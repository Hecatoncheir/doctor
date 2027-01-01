package app

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/catalog"
)

type Scenario struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Checks []string `json:"checks"`
}

var scenarios = []struct{ id, checks string }{
	{"slow", "system.memory memory.swap memory.oom cpu.usage cpu.load cpu.throttling system.pressure system.processes storage.io storage.space system.limits"},
	{"freezes", "system.watchdog system.kernel system.journal system.coredumps memory.oom memory.ecc system.pressure graphics.drm gpu.nvidia.errors storage.errors hardware.sensors"},
	{"black-screen", "graphics.session graphics.displays graphics.drm gpu.devices gpu.driver gpu.nvidia.errors gpu.temperature graphics.opengl graphics.vulkan system.kernel"},
	{"no-sound", "audio.pipewire audio.errors system.services.user hardware.bluetooth hardware.usb hardware.usb.events"},
	{"no-internet", "network.interfaces network.gateway network.ipv6 network.wifi network.vpn network.proxy network.mtu network.dns network.internet network.latency"},
	{"overheating", "hardware.sensors hardware.cooling hardware.fans gpu.temperature gpu.throttling cpu.throttling cpu.usage system.processes"},
	{"disk-full", "storage.space storage.mounts storage.inodes storage.deleted storage.snapshots storage.btrfs arch.cache arch.orphans"},
	{"slow-boot", "system.boot system.boot.slow system.services system.services.user system.timers system.kernel storage.fstab storage.errors arch.initramfs"},
	{"game-crashes", "system.coredumps memory.oom system.pressure gpu.driver gpu.memory gpu.temperature gpu.nvidia.errors graphics.vulkan graphics.opengl graphics.drm system.kernel"},
}

func (a *App) Scenarios() []Scenario {
	var result []Scenario
	for _, s := range scenarios {
		result = append(result, Scenario{ID: s.id, Name: a.Style.Text("symptom." + s.id), Checks: strings.Fields(s.checks)})
	}
	return result
}

type Hypothesis struct {
	Cause    string   `json:"cause"`
	Topic    string   `json:"topic"`
	Advice   string   `json:"advice"`
	Evidence []string `json:"evidence"`
}

type Diagnosis struct {
	Report
	Scenario    Scenario     `json:"scenario"`
	Hypotheses  []Hypothesis `json:"hypotheses"`
	Unavailable []string     `json:"unavailable"`
}

func (a *App) Diagnose(ctx context.Context, id string, notify func(Report)) (Diagnosis, error) {
	for _, s := range a.Scenarios() {
		if s.ID != id {
			continue
		}
		subset := *a
		subset.Settings.Selected = map[string]bool{}
		for _, e := range a.Entries {
			subset.Settings.Selected[e.ID] = slices.Contains(s.Checks, e.ID)
		}
		report := subset.run(ctx, "", runOptions{notify: notify})
		return a.Summarize(s, report), nil
	}
	return Diagnosis{}, fmt.Errorf("%s · %q", a.Style.Text("symptom.unknown"), id)
}

// Доказательства ссылаются на конкретные строки отчёта. Пропущенные проверки
// и ошибки доступа не считаются свидетельством неисправности компьютера.
func (a *App) Summarize(s Scenario, r Report) Diagnosis {
	d := Diagnosis{Report: r, Scenario: s, Hypotheses: []Hypothesis{}, Unavailable: []string{}}
	for _, item := range r.Results {
		switch item.Status {
		case "SKIP", "UNKNOWN", "ERROR":
			d.Unavailable = append(d.Unavailable, item.Code())
		case "WARN", "FAIL", "CRITICAL":
			topic := hypothesisTopic(s.ID, item)
			if topic == "" {
				continue
			}
			idx := slices.IndexFunc(d.Hypotheses, func(h Hypothesis) bool { return h.Topic == topic })
			if idx < 0 {
				idx = len(d.Hypotheses)
				d.Hypotheses = append(d.Hypotheses, Hypothesis{Topic: topic, Cause: a.Style.Text("cause." + topic), Advice: a.Style.Text("advice." + topic)})
			}
			h := &d.Hypotheses[idx]
			h.Evidence = append(h.Evidence, item.Code())
		}
	}
	return d
}

// Ошибки ввода геймпада не объясняют чёрный экран. Если остались
// только тайм-ауты DRM, добавляем их к графической гипотезе.
func hypothesisTopic(scenario string, item Item) string {
	if scenario != "black-screen" || item.ID != "system.kernel" || item.Status != "WARN" {
		return adviceTopic(item.ID)
	}
	alerts := journalCount(item.Result, "kernel.alerts")
	flips := journalCount(item.Result, "kernel.flip")
	crc := journalCount(item.Result, "kernel.dualsense")
	if alerts <= 0 || alerts != flips+crc {
		return "events"
	}
	if flips > 0 {
		return "graphics"
	}
	return ""
}

func (it Item) Code() string {
	if it.ID == "" || it.Status == "" || it.Status == Manual || it.Status == Waiting {
		return ""
	}
	return it.ID + "/" + strings.ToLower(it.Status)
}

func adviceTopic(id string) string {
	switch id {
	case "system.memory", "system.pressure", "system.processes":
		return "memory"
	case "system.boot", "system.boot.slow", "system.services", "system.services.user", "system.timers":
		return "boot"
	case "system.kernel", "system.journal", "system.coredumps", "system.watchdog":
		return "events"
	case "hardware.fans", "hardware.sensors", "hardware.cooling", "gpu.temperature", "gpu.throttling", "cpu.throttling":
		return "thermal"
	case "storage.errors", "storage.nvme", "storage.smart", "storage.btrfs":
		return "disk"
	case "network.dns":
		return "dns"
	case "network.internet", "network.latency":
		return "internet"
	case "arch.reboot":
		return "reboot"
	}
	prefix, _, _ := strings.Cut(id, ".")
	switch prefix {
	case "memory", "cpu", "storage", "network", "audio", "hardware", "power", "security", "arch", "system":
		return prefix
	case "gpu", "graphics":
		return "graphics"
	case "packages":
		return "arch"
	}
	return "other"
}

type Explanation struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Version string   `json:"version"`
	Code    string   `json:"code,omitempty"`
	Meaning string   `json:"meaning"`
	Sources []string `json:"sources"`
	Advice  string   `json:"advice"`
	Command string   `json:"command"`
}

func (a *App) Explain(raw string) (Explanation, error) {
	id, status, has := strings.Cut(raw, "/")
	i := slices.IndexFunc(a.Entries, func(e catalog.Entry) bool { return e.ID == id })
	if i < 0 || has && !slices.Contains([]string{"pass", "info", "skip", "unknown", "warn", "fail", "critical", "error"}, status) {
		return Explanation{}, fmt.Errorf("%s · %q", a.Style.Text("explain.unknown"), raw)
	}
	e := a.Entries[i]
	v := Explanation{ID: id, Name: a.Name(e), Version: e.Version, Sources: slices.Clone(e.Requires), Command: "doctor check " + id, Advice: a.advice(e)}
	if has {
		v.Code = raw
	} else {
		status = "check"
	}
	v.Meaning = a.Style.Text("meaning." + status)
	if status == "skip" || status == "unknown" || status == "error" {
		v.Advice = a.Style.Text("advice." + status)
	}
	return v, nil
}

func (a *App) advice(e catalog.Entry) string {
	if msg := a.Style.Module(e.ID, e.Translations)["explain"]; msg != "" {
		return msg
	}
	return a.Style.Text("advice." + adviceTopic(e.ID))
}

// RunExact не включает дочерние ID при ручном обновлении строки.
func (a *App) RunExact(ctx context.Context, id string) (Item, bool) {
	subset := *a
	subset.Settings.Selected = map[string]bool{}
	for _, e := range a.Entries {
		subset.Settings.Selected[e.ID] = e.ID == id
	}
	r := subset.run(ctx, "", runOptions{target: id})
	if len(r.Results) != 1 {
		return Item{}, false
	}
	return r.Results[0], true
}
