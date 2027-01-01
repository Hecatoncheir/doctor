package host

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
)

type journalRow struct {
	Boot       string          `json:"_BOOT_ID"`
	Comm       string          `json:"_COMM"`
	PID        string          `json:"_PID"`
	UID        string          `json:"_UID"`
	Unit       string          `json:"UNIT"`
	UserUnit   string          `json:"USER_UNIT"`
	JobResult  string          `json:"JOB_RESULT"`
	Identifier string          `json:"SYSLOG_IDENTIFIER"`
	Stamp      string          `json:"__REALTIME_TIMESTAMP"`
	Transport  string          `json:"_TRANSPORT"`
	Level      string          `json:"PRIORITY"`
	MessageID  string          `json:"MESSAGE_ID"`
	Message    json.RawMessage `json:"MESSAGE"`
}

type eventGroups map[string][]facts.EventGroup

func readSystemEvents(ctx context.Context, kernel *strings.Builder) (eventGroups, error) {
	return bootEvents(ctx, kernel, 0)
}

func bootEvents(ctx context.Context, kernel *strings.Builder, offset int) (eventGroups, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "journalctl", "-b", strconv.Itoa(offset), "--no-pager", "-n", "5000", "-o", "json", "--output-fields=MESSAGE,MESSAGE_ID,_TRANSPORT,PRIORITY,SYSLOG_IDENTIFIER,_COMM,_PID,_UID,UNIT,USER_UNIT,JOB_RESULT")
	if kernel != nil {
		cmd.Args = append(cmd.Args, "-k")
	}
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	cmd.WaitDelay = time.Second
	var out, diagnostic limitedOutput
	out.max = 12 << 20
	diagnostic.max = 8192
	cmd.Stdout, cmd.Stderr = &out, &diagnostic
	if err := cmd.Run(); err != nil || diagnostic.buf.Len() > 0 {
		return nil, fmt.Errorf("journalctl: нет полной выборки загрузки")
	}
	return parseJournal(out.buf.Bytes(), kernel)
}

type limitedOutput struct {
	buf bytes.Buffer
	max int
}

func (o *limitedOutput) Write(data []byte) (int, error) {
	if len(data) > o.max-o.buf.Len() {
		return 0, fmt.Errorf("превышен размер ответа")
	}
	return o.buf.Write(data)
}

func parseJournal(data []byte, kernel *strings.Builder) (eventGroups, error) {
	groups := eventGroups{"audio.errors": {}, "hardware.usb.events": {}, "system.kernel": {}, "system.journal": {}, "system.watchdog": {}, "system.coredumps": {}}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, fmt.Errorf("журнал недоступен")
	}
	products := map[string]string{}
	pending := recoveries{}
	rows := 0
	for line := range bytes.Lines(data) {
		rows++
		var row journalRow
		if err := json.Unmarshal(line, &row); err != nil {
			return nil, fmt.Errorf("journalctl: неверная запись")
		}
		stamp, err := strconv.ParseInt(row.Stamp, 10, 64)
		if err != nil || stamp <= 0 {
			return nil, fmt.Errorf("journalctl: нет времени события")
		}
		when := time.UnixMicro(stamp).UTC().Format(time.RFC3339)
		var msg string
		_ = json.Unmarshal(row.Message, &msg)
		if kernel != nil && row.Transport == "kernel" {
			kernel.WriteString(msg)
			kernel.WriteByte('\n')
		}
		if row.Transport == "kernel" && strings.HasPrefix(msg, "usb ") {
			groups.usbEvent(products, msg, when)
		}
		if !pending.observe(groups, row, stamp, when, msg) {
			groups.addRow(row, when, strings.ToLower(msg))
		}
	}
	for _, failures := range pending {
		for _, f := range failures {
			groups.record("system.journal", f.kind, f.when)
		}
	}
	slices.SortFunc(groups["system.journal"], func(a, b facts.EventGroup) int { return strings.Compare(a.Kind, b.Kind) })
	if rows >= 5000 {
		groups["limited"] = []facts.EventGroup{{}}
	}
	return groups, nil
}

func (groups eventGroups) addRow(row journalRow, when, msg string) {
	if row.MessageID == "fc2e22bc6ee647b6b90729ab34a250b1" {
		groups.record("system.coredumps", "coredump", when)
	}
	if row.Identifier == "pipewire" || row.Identifier == "wireplumber" || row.Identifier == "pipewire-pulse" {
		if strings.Contains(msg, "xrun") || strings.Contains(msg, "underrun") || (len(row.Level) == 1 && row.Level >= "0" && row.Level <= "3") {
			groups.record("audio.errors", row.Identifier, when)
		}
	}
	if row.Transport == "kernel" {
		for _, kind := range []string{"soft lockup", "hard lockup", "blocked for more than", "rcu stall", "detected stalls"} {
			if strings.Contains(msg, kind) {
				groups.record("system.watchdog", kind, when)
				break
			}
		}
	}
	if len(row.Level) != 1 || row.Level < "0" || row.Level > "3" {
		return
	}
	if row.Transport == "kernel" {
		if strings.TrimSpace(msg) != "" {
			groups.record("system.kernel", kernelKind(msg), when)
		}
		return
	}
	level := []string{"emerg", "alert", "crit", "err"}[row.Level[0]-'0']
	if level == "err" {
		switch {
		case row.Identifier == "bluetoothd" && strings.Contains(msg, "a2dp-sink profile connect failed"):
			level = "a2dp.failed"
		case row.Identifier == "steam-runtime-steam-remote" && strings.Contains(msg, "steam is not running"):
			level = "steam.failed"
		}
	}
	groups.record("system.journal", level, when)
}

func cpuVendor(cpuinfo string) string {
	for line := range strings.Lines(cpuinfo) {
		key, v, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(key) == "vendor_id" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func kernelKind(msg string) string {
	if strings.TrimSpace(msg) == "virt/tdx: tdx not supported by the host platform" {
		return "virt/tdx: unsupported"
	}
	if strings.Contains(msg, "dualsense input crc") {
		switch {
		case strings.HasPrefix(msg, "playstation 0005:"):
			return "DualSense CRC (Bluetooth)"
		case strings.HasPrefix(msg, "playstation 0003:"):
			return "DualSense CRC (USB)"
		default:
			return "DualSense CRC"
		}
	}
	if strings.Contains(msg, "nvidia") && strings.Contains(msg, "drm") && strings.Contains(msg, "flip event timeout") && !strings.Contains(msg, "xid") {
		return "NVIDIA DRM Flip timeout"
	}
	for _, kind := range []string{"out of memory", "i/o error", "acpi", "firmware", "usb", "nvme", "pcie", "rtw89", "iwlwifi", "ath11k", "ath12k", "virt/tdx", "gpu", "watchdog", "thermal", "segfault", "bluetooth", "drm"} {
		if strings.Contains(msg, kind) {
			return kind
		}
	}
	return "kernel"
}

func (groups eventGroups) record(id, kind, when string) {
	entries := groups[id]
	i := slices.IndexFunc(entries, func(g facts.EventGroup) bool { return g.Kind == kind })
	if i < 0 {
		groups[id] = append(entries, facts.EventGroup{Kind: kind, Count: 1, First: when, Last: when})
		return
	}
	entries[i].Count++
	entries[i].First = min(entries[i].First, when)
	entries[i].Last = max(entries[i].Last, when)
}

// Устройство может исчезнуть из sysfs или смениться на том же порту.
func (groups eventGroups) usbEvent(products map[string]string, msg, when string) {
	port, body, ok := strings.Cut(strings.TrimPrefix(msg, "usb "), ": ")
	if !ok || !usbPort.MatchString(port) {
		return
	}
	switch {
	case strings.HasPrefix(body, "new "), strings.HasPrefix(body, "New USB device found"):
		delete(products, port)
	case strings.HasPrefix(body, "Product: "):
		products[port] = label(strings.TrimPrefix(body, "Product: "))
	case strings.HasPrefix(strings.ToLower(body), "usb disconnect"):
		name := port
		if products[port] != "" {
			name += " · " + products[port]
		}
		groups.record("hardware.usb.events", name, when)
		delete(products, port)
	}
}

type bootReader func(context.Context, *strings.Builder, int) (eventGroups, error)

// Сравниваем только категории ошибок. В WASM не передаём тексты сообщений.
func compareBoots(ctx context.Context, current eventGroups, read bootReader) []facts.EventGroup {
	result := slices.Clone(current["system.kernel"])
	if len(result) == 0 {
		return result
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	compared, limited := 0, len(current["limited"])
	seen := map[string]int{}
	for offset := -1; offset >= -3 && ctx.Err() == nil; offset-- {
		previous, err := read(ctx, &strings.Builder{}, offset)
		if err != nil {
			continue
		}
		compared++
		limited += len(previous["limited"])
		for _, group := range previous["system.kernel"] {
			seen[group.Kind]++
		}
	}
	for i, g := range result {
		if g.Kind == "virt/tdx: unsupported" {
			result[i].CPUVendor = cpuVendor(sysValue("/proc", "cpuinfo"))
		}
		result[i].Compared = &compared
		result[i].Seen = seen[g.Kind]
		result[i].Limited = limited
	}
	return result
}
