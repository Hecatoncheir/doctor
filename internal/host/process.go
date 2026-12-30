package host

import (
	"cmp"
	"context"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

type procSample struct {
	pid                 int
	name                string
	started, ticks, rss uint64
}

func parseProc(raw string) (procSample, bool) {
	// Имя в скобках само может содержать пробелы и закрывающие скобки.
	left, right := strings.IndexByte(raw, '('), strings.LastIndexByte(raw, ')')
	if left < 1 || right <= left+1 {
		return procSample{}, false
	}
	fields := strings.Fields(raw[right+1:])
	if len(fields) < 22 {
		return procSample{}, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(raw[:left]))
	if err != nil || pid <= 0 {
		return procSample{}, false
	}
	var v [4]uint64
	for i, j := range []int{11, 12, 19, 21} {
		v[i], err = strconv.ParseUint(fields[j], 10, 64)
		if err != nil {
			return procSample{}, false
		}
	}
	name := strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return '?'
		}
		return r
	}, raw[left+1:right])
	return procSample{pid, name, v[2], v[0] + v[1], v[3] * uint64(os.Getpagesize())}, true
}

func procSnapshot(ctx context.Context) (map[int]procSample, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}
	sample := map[int]procSample{}
	for _, e := range entries {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		data, err := os.ReadFile("/proc/" + e.Name() + "/stat")
		if err != nil {
			continue
		}
		if v, ok := parseProc(string(data)); ok {
			sample[v.pid] = v
		}
	}
	return sample, nil
}

func topProcesses(before, after map[int]procSample, total uint64) p.Processes {
	values := []p.Process{}
	for pid, v := range after {
		prev, ok := before[pid]
		if !ok || prev.started != v.started || v.ticks < prev.ticks || total == 0 {
			continue
		}
		cpu := 100 * float64(v.ticks-prev.ticks) / float64(total)
		values = append(values, p.Process{PID: pid, Name: v.name, CPU: cpu, RSS: v.rss})
	}
	n := min(5, len(values))
	slices.SortFunc(values, func(a, b p.Process) int { return cmp.Or(cmp.Compare(b.CPU, a.CPU), cmp.Compare(a.PID, b.PID)) })
	cpu := slices.Clone(values[:n])
	slices.SortFunc(values, func(a, b p.Process) int { return cmp.Or(cmp.Compare(b.RSS, a.RSS), cmp.Compare(a.PID, b.PID)) })
	return p.Processes{CPU: cpu, Memory: values[:n]}
}

func processes(ctx context.Context) (p.Processes, error) {
	t1, err := readCPU()
	if err != nil {
		return p.Processes{}, err
	}
	before, err := procSnapshot(ctx)
	if err != nil {
		return p.Processes{}, err
	}
	select {
	case <-ctx.Done():
		return p.Processes{}, ctx.Err()
	case <-time.After(250 * time.Millisecond):
	}
	after, err := procSnapshot(ctx)
	if err != nil {
		return p.Processes{}, err
	}
	t2, err := readCPU()
	if err != nil {
		return p.Processes{}, err
	}
	if t2["cpu"].Total <= t1["cpu"].Total {
		return topProcesses(nil, nil, 0), nil
	}
	return topProcesses(before, after, t2["cpu"].Total-t1["cpu"].Total), nil
}
