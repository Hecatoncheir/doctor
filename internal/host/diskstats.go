package host

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func diskCounters(raw string) (p.DiskCounters, bool) {
	fields := strings.Fields(raw)
	var v p.DiskCounters
	if len(fields) < 8 {
		return v, false
	}
	for i, ptr := range []*uint64{&v.Reads, nil, &v.ReadSectors, &v.ReadMS, &v.Writes, nil, &v.WriteSectors, &v.WriteMS} {
		if ptr == nil {
			continue
		}
		n, err := strconv.ParseUint(fields[i], 10, 64)
		if err != nil {
			return p.DiskCounters{}, false
		}
		*ptr = n
	}
	return v, true
}

func readDisks() map[string]p.DiskCounters {
	counters := map[string]p.DiskCounters{}
	// Только целые диски, без повторного подсчёта разделов и виртуальных устройств.
	devices, _ := filepath.Glob("/sys/block/*/device")
	for _, path := range devices {
		dir := filepath.Dir(path)
		if v, ok := diskCounters(sysValue(dir, "stat")); ok {
			counters[filepath.Base(dir)] = v
		}
	}
	return counters
}

func diskSample(ctx context.Context) (p.DiskSample, error) {
	s := p.DiskSample{Before: readDisks()}
	start := time.Now()
	select {
	case <-ctx.Done():
		return s, ctx.Err()
	case <-time.After(250 * time.Millisecond):
	}
	s.After = readDisks()
	s.Seconds = time.Since(start).Seconds()
	return s, nil
}
