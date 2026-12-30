package host

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func trimStatus(ctx context.Context) (p.Trim, error) {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return p.Trim{}, err
	}
	fact := p.Trim{Volumes: trimVolumes(string(data), "/sys/dev/block")}
	timer := unitProperties(ctx, "fstrim.timer", "LoadState,ActiveState,UnitFileState,LastTriggerUSec,NextElapseUSecRealtime")
	fact.Timer = timer["ActiveState"]
	if timer["LoadState"] == "not-found" {
		fact.Timer = "not-found"
	}
	fact.Enabled = timer["UnitFileState"]
	fact.Last = timer["LastTriggerUSec"]
	fact.Next = timer["NextElapseUSecRealtime"]
	service := unitProperties(ctx, "fstrim.service", "LoadState,Result,ExecMainExitTimestamp")
	if service["LoadState"] == "loaded" && (service["ExecMainExitTimestamp"] != "" || service["Result"] != "success") {
		fact.ServiceResult = service["Result"]
	}
	return fact, nil
}

func unitProperties(ctx context.Context, unit, properties string) map[string]string {
	data, err := run(ctx, "systemctl", "show", "--no-pager", "-p", properties, unit)
	if err != nil {
		return nil
	}
	out := map[string]string{}
	for line := range strings.Lines(string(data)) {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if ok {
			out[k] = v
		}
	}
	return out
}

func trimVolumes(data, root string) []p.TrimVolume {
	out := []p.TrimVolume{}
	seen := map[string]bool{}
	for line := range strings.Lines(data) {
		m, ok := parseMount(line)
		if !ok || m.ReadOnly || seen[m.Device] {
			continue
		}
		seen[m.Device] = true
		out = append(out, p.TrimVolume{
			Device: m.Device, Path: mountLabel(m.Path),
			Online: onlineDiscard(line), DiscardMax: discardMax(root, m.Device),
		})
	}
	return out
}

func onlineDiscard(line string) bool {
	left, right, _ := strings.Cut(line, " - ")
	fields, fs := strings.Fields(left), strings.Fields(right)
	if len(fields) < 6 || len(fs) < 3 {
		return false
	}
	for _, v := range strings.Split(fields[5]+","+fs[2], ",") {
		if v == "discard" || v == "discard=async" || v == "discard=sync" {
			return true
		}
	}
	return false
}

func discardMax(root, device string) *uint64 {
	dir, err := filepath.EvalSymlinks(filepath.Join(root, device))
	if err != nil {
		return nil
	}
	if sysValue(dir, "partition") != "" {
		dir = filepath.Dir(dir)
	}
	return byteCount(dir, "queue/discard_max_bytes")
}
