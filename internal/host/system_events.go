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
	Identifier string          `json:"SYSLOG_IDENTIFIER"`
	Stamp      string          `json:"__REALTIME_TIMESTAMP"`
	Transport  string          `json:"_TRANSPORT"`
	Level      string          `json:"PRIORITY"`
	MessageID  string          `json:"MESSAGE_ID"`
	Message    json.RawMessage `json:"MESSAGE"`
}

type eventGroups map[string][]facts.EventGroup

func readSystemEvents(ctx context.Context, kernel *strings.Builder) (eventGroups, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "journalctl", "-b", "--no-pager", "-n", "5000", "-o", "json", "--output-fields=MESSAGE,MESSAGE_ID,_TRANSPORT,PRIORITY,SYSLOG_IDENTIFIER")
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
		return nil, fmt.Errorf("journalctl: нет полной выборки текущей загрузки")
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
	for line := range bytes.Lines(data) {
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
		groups.addRow(row, when, strings.ToLower(msg))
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
	if row.Transport == "kernel" && strings.HasPrefix(msg, "usb ") {
		port, _, ok := strings.Cut(strings.TrimPrefix(msg, "usb "), ": usb disconnect")
		if ok && usbPort.MatchString(port) {
			groups.record("hardware.usb.events", port, when)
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
	groups.record("system.journal", level, when)
}

func kernelKind(msg string) string {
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
