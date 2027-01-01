package host

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
)

func systemUnits(ctx context.Context, user bool) (facts.UnitState, error) {
	args := []string{"list-units", "--all", "--plain", "--no-legend", "--no-pager", "--full"}
	if user {
		args = append(args, "--user", "--type=service")
	} else {
		args = append(args, "--type=timer")
	}
	data, err := run(ctx, "systemctl", args...)
	if err != nil {
		return facts.UnitState{}, err
	}
	return unitState(string(data))
}

func unitState(raw string) (facts.UnitState, error) {
	v := facts.UnitState{Failed: []string{}}
	for line := range strings.Lines(raw) {
		f := strings.Fields(line)
		if len(f) < 4 {
			return v, fmt.Errorf("systemctl: неверный список служб")
		}
		v.Total++
		if f[2] == "failed" || f[1] == "error" || f[1] == "bad-setting" {
			v.Failed = append(v.Failed, f[0])
		}
	}
	return v, nil
}

func synchronized(ctx context.Context) (bool, error) {
	raw, err := run(ctx, "timedatectl", "show", "-p", "NTPSynchronized", "--value")
	if err != nil {
		return false, err
	}
	switch strings.TrimSpace(string(raw)) {
	case "yes":
		return true, nil
	case "no":
		return false, nil
	}
	return false, fmt.Errorf("timedatectl: нет статуса синхронизации")
}

func bootTimes(ctx context.Context) (facts.Boot, error) {
	raw, err := run(ctx, "systemctl", "show", "-p", "FinishTimestampMonotonic", "-p", "UserspaceTimestampMonotonic")
	if err != nil {
		return facts.Boot{}, err
	}
	return parseBoot(string(raw))
}

func parseBoot(raw string) (facts.Boot, error) {
	values := map[string]uint64{}
	for line := range strings.Lines(raw) {
		k, v, _ := strings.Cut(strings.TrimSpace(line), "=")
		n, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			return facts.Boot{}, fmt.Errorf("systemctl: некорректное время")
		}
		values[k] = n
	}
	finish, start := values["FinishTimestampMonotonic"], values["UserspaceTimestampMonotonic"]
	if start == 0 || finish < start {
		return facts.Boot{}, fmt.Errorf("загрузка не завершена или время недоступно")
	}
	return facts.Boot{Total: float64(finish) / 1e6, Userspace: float64(finish-start) / 1e6}, nil
}

func startupUnits(ctx context.Context) ([]facts.StartupUnit, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "systemd-analyze", "blame", "--no-pager")
	cmd.Env = append(os.Environ(), "LC_ALL=C", "SYSTEMD_COLORS=0")
	cmd.WaitDelay = time.Second
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("systemd-analyze: %w", err)
	}
	units, err := parseBlame(string(raw))
	if err != nil {
		return nil, err
	}
	for i, u := range units {
		if u.Name != "NetworkManager-wait-online.service" {
			continue
		}
		chain := exec.CommandContext(ctx, "systemd-analyze", "critical-chain", "--no-pager")
		chain.Env = cmd.Env
		if data, e := chain.Output(); e == nil {
			units[i].Critical = criticalWait(string(data))
		}
	}
	return units, nil
}

func parseBlame(raw string) ([]facts.StartupUnit, error) {
	var out []facts.StartupUnit
	for line := range strings.Lines(raw) {
		f := strings.Fields(line)
		if len(f) < 2 || !strings.HasSuffix(f[len(f)-1], ".service") {
			continue
		}
		if len(out) >= 10 && f[len(f)-1] != "NetworkManager-wait-online.service" {
			continue
		}
		duration := strings.NewReplacer("min", "m", "us", "µs").Replace(strings.Join(f[:len(f)-1], ""))
		d, err := time.ParseDuration(duration)
		if err != nil || d < 0 {
			return nil, fmt.Errorf("systemd-analyze: неверная длительность")
		}
		out = append(out, facts.StartupUnit{Name: f[len(f)-1], Seconds: d.Seconds()})
		if len(out) > 10 {
			break
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("systemd-analyze: нет времени запуска служб")
	}
	return out, nil
}

// Учитываем только имена узлов в дереве, без поясняющего текста systemd.
func criticalWait(raw string) *bool {
	found := false
	for line := range strings.Lines(raw) {
		fields := strings.Fields(strings.TrimLeft(line, " \t│├─└┬|\x60+-"))
		if len(fields) == 0 {
			continue
		}
		if fields[0] == "NetworkManager-wait-online.service" {
			return new(true)
		}
		if strings.HasSuffix(fields[0], ".target") || strings.HasSuffix(fields[0], ".service") {
			found = true
		}
	}
	if !found {
		return nil
	}
	return new(false)
}
