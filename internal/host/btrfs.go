package host

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func btrfsMounts() ([]string, error) {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return nil, err
	}
	var paths []string
	seen := map[string]bool{}
	for line := range strings.Lines(string(data)) {
		_, right, ok := strings.Cut(line, " - btrfs ")
		if !ok {
			continue
		}
		source, _, _ := strings.Cut(right, " ")
		m, valid := parseMount(line)
		if !valid || seen[source] {
			continue
		}
		seen[source] = true
		paths = append(paths, m.Path)
	}
	return paths, nil
}

func btrfsReport[T any](ctx context.Context, read func(context.Context, string) T) ([]T, error) {
	paths, err := btrfsMounts()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out := make([]T, 0, len(paths))
	for _, path := range paths {
		out = append(out, read(ctx, path))
	}
	return out, nil
}

// Не обрабатываем частичный список как полный.
type btrfsOutput struct{ buf bytes.Buffer }

func (o *btrfsOutput) Write(data []byte) (int, error) {
	if o.buf.Len()+len(data) > 4<<20 {
		return 0, fmt.Errorf("слишком большой ответ btrfs")
	}
	return o.buf.Write(data)
}

func btrfsRead(ctx context.Context, args ...string) (string, bool) {
	cmd := exec.CommandContext(ctx, "btrfs", args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	cmd.WaitDelay = time.Second
	var out, diagnostic btrfsOutput
	cmd.Stdout = &out
	cmd.Stderr = &diagnostic
	if cmd.Run() != nil || diagnostic.buf.Len() != 0 {
		return "", false
	}
	return out.buf.String(), true
}

func readBtrfs(ctx context.Context, path string) p.BtrfsHealth {
	d := p.BtrfsHealth{Path: mountLabel(path)}
	if out, ok := btrfsRead(ctx, "device", "stats", path); ok {
		d.Errors = deviceStats(out)
	}
	if out, ok := btrfsRead(ctx, "scrub", "status", path); ok {
		d.Scrub, d.ScrubErrors = scrubStatus(out)
	}
	return d
}

func deviceStats(out string) map[string]uint64 {
	values := map[string]uint64{}
	keys := []string{"write_io_errs", "read_io_errs", "flush_io_errs", "corruption_errs", "generation_errs"}
	for line := range strings.Lines(out) {
		_, tail, ok := strings.Cut(line, "].")
		if !ok {
			continue
		}
		f := strings.Fields(tail)
		if len(f) != 2 || !slices.Contains(keys, f[0]) {
			continue
		}
		n, err := strconv.ParseUint(f[1], 10, 64)
		if err != nil {
			return nil
		}
		values[f[0]] += n
	}
	if len(values) != len(keys) {
		return nil
	}
	return values
}

func scrubStatus(out string) (string, *bool) {
	var status string
	var problems *bool
	for line := range strings.Lines(out) {
		field, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.TrimSpace(field) {
		case "Status":
			switch v {
			case "finished", "running", "canceled", "cancelled", "aborted", "interrupted":
				status = v
			}
		case "Error summary":
			if v == "no errors found" {
				problems = new(false)
			} else if strings.Contains(v, "=") {
				problems = new(true)
			}
		}
	}
	return status, problems
}

func readSnapshots(ctx context.Context, path string) p.Snapshots {
	d := p.Snapshots{Path: mountLabel(path)}
	out, ok := btrfsRead(ctx, "subvolume", "list", "-s", path)
	if !ok {
		return d
	}
	ids := snapshotIDs(out)
	if ids == nil {
		return d
	}
	d.Count = new(len(ids))
	if len(ids) == 0 {
		d.Exclusive = new(uint64(0))
		return d
	}
	if groups, ok := btrfsRead(ctx, "qgroup", "show", "--raw", path); ok {
		d.Exclusive = exclusiveBytes(ids, groups)
	}
	return d
}

func snapshotIDs(out string) map[string]bool {
	ids := map[string]bool{}
	for line := range strings.Lines(out) {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) < 3 || f[0] != "ID" || !digits.MatchString(f[1]) {
			return nil
		}
		ids["0/"+f[1]] = true
	}
	return ids
}

func exclusiveBytes(ids map[string]bool, out string) *uint64 {
	var total uint64
	seen := map[string]bool{}
	for line := range strings.Lines(out) {
		f := strings.Fields(line)
		if len(f) < 3 || !ids[f[0]] || seen[f[0]] {
			continue
		}
		size, err := strconv.ParseUint(f[2], 10, 64)
		if err != nil || ^uint64(0)-total < size {
			return nil
		}
		total += size
		seen[f[0]] = true
	}
	if len(ids) != len(seen) {
		return nil
	}
	return &total
}
