package host

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func memInfo(raw string) map[string]uint64 {
	values := map[string]uint64{}
	for line := range strings.Lines(raw) {
		f := strings.Fields(line)
		if len(f) != 3 || f[2] != "kB" {
			continue
		}
		n, err := strconv.ParseUint(f[1], 10, 54)
		if err == nil {
			values[strings.TrimSuffix(f[0], ":")] = n * 1024
		}
	}
	return values
}

func capacity(v map[string]uint64, total, free string) (p.Capacity, error) {
	t, ok1 := v[total]
	a, ok2 := v[free]
	if !ok1 || !ok2 || a > t {
		return p.Capacity{}, fmt.Errorf("недоступны %s или %s", total, free)
	}
	return p.Capacity{Total: t, Available: a}, nil
}

func ram(v map[string]uint64) (p.Memory, error) {
	c, err := capacity(v, "MemTotal", "MemAvailable")
	r := p.Memory{Capacity: c}
	if n, ok := v["Cached"]; ok {
		r.Cached = &n
	}
	if n, ok := v["Buffers"]; ok {
		r.Buffers = &n
	}
	if n, ok := v["SReclaimable"]; ok {
		r.Reclaimable = &n
	}
	return r, err
}

func vmCounters() map[string]*uint64 {
	values := map[string]*uint64{}
	for line := range strings.Lines(sysValue("/proc", "vmstat")) {
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		switch f[0] {
		case "pswpin", "pswpout", "oom_kill":
			n, err := strconv.ParseUint(f[1], 10, 64)
			if err == nil {
				values[f[0]] = &n
			}
		}
	}
	return values
}

func pageDelta(a, b *uint64) *uint64 {
	if a == nil || b == nil || *b < *a {
		return nil
	}
	return new((*b - *a) * uint64(os.Getpagesize()))
}

// Настроенное устройство ZRAM может использоваться как файловая система.
func onlyZRAM(data string) *bool {
	found := false
	for line := range strings.Lines(data) {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] == "Filename" {
			continue
		}
		if len(fields) != 5 {
			return nil
		}
		id, ok := strings.CutPrefix(fields[0], "/dev/zram")
		if !ok || !digits.MatchString(id) || fields[1] != "partition" {
			return new(false)
		}
		found = true
	}
	if !found {
		return nil
	}
	return new(true)
}

func swap(ctx context.Context, v map[string]uint64) (facts.Swap, error) {
	c, err := capacity(v, "SwapTotal", "SwapFree")
	r := facts.Swap{Swap: p.Swap{Capacity: c}}
	if err != nil || c.Total == 0 {
		return r, err
	}
	if mem, err := capacity(v, "MemTotal", "MemAvailable"); err == nil && mem.Total > 0 {
		r.RAM = &mem
	}
	r.ZRAMOnly = onlyZRAM(sysValue("/proc", "swaps"))
	a := vmCounters()
	start := time.Now()
	select {
	case <-ctx.Done():
		return r, ctx.Err()
	case <-time.After(250 * time.Millisecond):
	}
	b := vmCounters()
	r.Seconds = time.Since(start).Seconds()
	r.In = pageDelta(a["pswpin"], b["pswpin"])
	r.Out = pageDelta(a["pswpout"], b["pswpout"])
	return r, nil
}

func zram(root string) ([]p.ZRAM, error) {
	devices, err := filepath.Glob(root + "/zram[0-9]*")
	if err != nil {
		return nil, err
	}
	out := []p.ZRAM{}
	for _, dir := range devices {
		size := byteCount(dir, "disksize")
		if size == nil {
			return nil, fmt.Errorf("нет размера %s", filepath.Base(dir))
		}
		if *size == 0 {
			continue
		}
		d := p.ZRAM{Device: filepath.Base(dir), Size: *size}
		fields := strings.Fields(sysValue(dir, "mm_stat"))
		for i, ptr := range []*uint64{&d.Original, &d.Compressed, &d.Allocated} {
			if i >= len(fields) {
				return nil, fmt.Errorf("неполный mm_stat %s", d.Device)
			}
			*ptr, err = strconv.ParseUint(fields[i], 10, 64)
			if err != nil {
				return nil, err
			}
		}
		if _, tail, ok := strings.Cut(sysValue(dir, "comp_algorithm"), "["); ok {
			d.Algorithm, _, _ = strings.Cut(tail, "]")
		}
		out = append(out, d)
	}
	return out, nil
}

func ecc() []p.ECC {
	paths, _ := filepath.Glob("/sys/devices/system/edac/mc/mc[0-9]*")
	out := []p.ECC{}
	for _, dir := range paths {
		out = append(out, p.ECC{Controller: filepath.Base(dir), Corrected: byteCount(dir, "ce_count"), Uncorrected: byteCount(dir, "ue_count")})
	}
	return out
}
