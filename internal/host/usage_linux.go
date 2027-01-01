package host

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/Hecatoncheir/doctor/internal/facts"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
	"golang.org/x/sys/unix"
)

type inode struct{ dev, ino uint64 }

func diskTop(items []p.DiskItem) []p.DiskItem {
	slices.SortFunc(items, func(a, b p.DiskItem) int { return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), cmp.Compare(a.Label, b.Label)) })
	return items[:min(len(items), 10)]
}

func localDevices(data string) map[uint64]bool {
	devices := map[uint64]bool{}
	for line := range strings.Lines(data) {
		m, ok := parseMount(line)
		if !ok {
			continue
		}
		var major, minor uint32
		if _, err := fmt.Sscanf(m.Device, "%d:%d", &major, &minor); err == nil {
			devices[unix.Mkdev(major, minor)] = true
		}
	}
	return devices
}

func deletedFiles(ctx context.Context) (p.DiskUsage, error) {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return p.DiskUsage{}, err
	}
	return openDeleted(ctx, "/proc", localDevices(string(data)))
}

func openDeleted(ctx context.Context, root string, devices map[uint64]bool) (p.DiskUsage, error) {
	r := p.DiskUsage{Largest: []p.DiskItem{}}
	procs, err := os.ReadDir(root)
	if err != nil {
		return r, err
	}
	seen := map[inode]bool{}
	for _, proc := range procs {
		if err := ctx.Err(); err != nil {
			return r, err
		}
		if _, err := strconv.Atoi(proc.Name()); err != nil {
			continue
		}
		dir := filepath.Join(root, proc.Name(), "fd")
		fds, err := os.ReadDir(dir)
		if err != nil {
			if !os.IsNotExist(err) {
				r.Skipped++
			}
			continue
		}
		countDeleted(&r, dir, proc.Name(), fds, devices, seen)
	}
	r.Largest = diskTop(r.Largest)
	return r, nil
}

func countDeleted(r *p.DiskUsage, dir, pid string, fds []os.DirEntry, devices map[uint64]bool, seen map[inode]bool) {
	for _, fd := range fds {
		path := filepath.Join(dir, fd.Name())
		target, err := os.Readlink(path)
		if err != nil || !strings.HasSuffix(target, " (deleted)") {
			continue
		}
		var stat unix.Stat_t
		if unix.Stat(path, &stat) != nil || stat.Mode&unix.S_IFMT != unix.S_IFREG || stat.Nlink != 0 || !devices[stat.Dev] {
			continue
		}
		key := inode{stat.Dev, stat.Ino}
		if seen[key] {
			continue
		}
		seen[key] = true
		size := uint64(stat.Blocks) * 512
		r.Bytes += size
		r.Count++
		r.Largest = append(r.Largest, p.DiskItem{Label: "PID " + pid, Bytes: size})
	}
}

// Полный обход доступен только для явного запуска тяжёлой проверки.
func largeDirs(ctx context.Context) (facts.DiskUsage, error) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) || filepath.Clean(home) == "/" {
		return facts.DiskUsage{}, fmt.Errorf("домашний каталог недоступен")
	}
	mounts, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return facts.DiskUsage{}, err
	}
	boundaries := map[string]bool{}
	for line := range strings.Lines(string(mounts)) {
		if f := strings.Fields(line); len(f) > 4 {
			boundaries[unescapeMount.Replace(f[4])] = true
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	return directorySizes(ctx, home, boundaries)
}

// Для каждого из первых четырёх уровней сохраняются только десять лидеров.
// Размер каждой папки уже включает всё её поддерево.
type directoryScan struct {
	boundaries map[string]bool
	seen       map[inode]bool
	top        [4][]p.DiskItem
	result     facts.DiskUsage
}

func directorySizes(ctx context.Context, root string, boundaries map[string]bool) (facts.DiskUsage, error) {
	scan := directoryScan{boundaries: boundaries, seen: map[inode]bool{}}
	size, err := scan.walk(ctx, root, "~", 0)
	if err != nil {
		return facts.DiskUsage{}, err
	}
	scan.result.Bytes = size
	scan.result.Largest = append([]p.DiskItem{}, scan.top[0]...)
	for _, items := range scan.top[1:] {
		scan.result.Nested = append(scan.result.Nested, items...)
	}
	return scan.result, nil
}

func (s *directoryScan) walk(ctx context.Context, path, label string, depth int) (uint64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		if depth == 0 {
			return 0, fmt.Errorf("не удалось прочитать домашний каталог")
		}
		s.result.Skipped++
		return 0, nil
	}
	var total uint64
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if entry.Type()&os.ModeSymlink != 0 || depth == 0 && !entry.IsDir() {
			continue
		}
		size, err := s.entrySize(ctx, path, label, depth, entry)
		if err != nil {
			return 0, err
		}
		total += size
	}
	return total, nil
}

func (s *directoryScan) entrySize(ctx context.Context, path, label string, depth int, entry os.DirEntry) (uint64, error) {
	child := filepath.Join(path, entry.Name())
	if s.boundaries[child] {
		return 0, nil
	}
	size := s.blocks(entry)
	if !entry.IsDir() {
		return size, nil
	}
	if depth < len(s.top) {
		label += "/" + entry.Name()
	}
	subtotal, err := s.walk(ctx, child, label, depth+1)
	if err != nil {
		return 0, err
	}
	size += subtotal
	s.record(depth, label, size)
	return size, nil
}

func (s *directoryScan) record(depth int, label string, size uint64) {
	if depth >= len(s.top) {
		return
	}
	if depth == 0 {
		s.result.Count++
	}
	label = strings.Map(func(c rune) rune {
		if !unicode.IsPrint(c) {
			return '?'
		}
		return c
	}, label)
	s.top[depth] = diskTop(append(s.top[depth], p.DiskItem{Label: label, Bytes: size}))
}

func (s *directoryScan) blocks(entry os.DirEntry) uint64 {
	info, err := entry.Info()
	if err != nil {
		s.result.Skipped++
		return 0
	}
	st := info.Sys().(*syscall.Stat_t)
	if !info.IsDir() && st.Nlink > 1 {
		id := inode{st.Dev, st.Ino}
		if s.seen[id] {
			return 0
		}
		s.seen[id] = true
	}
	return uint64(st.Blocks) * 512
}
