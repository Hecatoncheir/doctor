package host

import (
	"cmp"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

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
func largeDirs(ctx context.Context) (p.DiskUsage, error) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) || filepath.Clean(home) == "/" {
		return p.DiskUsage{}, fmt.Errorf("домашний каталог недоступен")
	}
	mounts, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return p.DiskUsage{}, err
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

func directorySizes(ctx context.Context, root string, boundaries map[string]bool) (p.DiskUsage, error) {
	r := p.DiskUsage{Largest: []p.DiskItem{}}
	entries, err := os.ReadDir(root)
	if err != nil {
		return r, fmt.Errorf("не удалось прочитать домашний каталог")
	}
	seen := map[inode]bool{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		path := filepath.Join(root, e.Name())
		var size uint64
		err = filepath.WalkDir(path, func(name string, d fs.DirEntry, err error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				r.Skipped++
				return nil
			}
			if boundaries[name] && d.IsDir() {
				return filepath.SkipDir
			}
			if d.Type()&os.ModeSymlink != 0 {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				r.Skipped++
				return nil
			}
			st := info.Sys().(*syscall.Stat_t)
			if !info.IsDir() && st.Nlink > 1 {
				id := inode{st.Dev, st.Ino}
				if seen[id] {
					return nil
				}
				seen[id] = true
			}
			size += uint64(st.Blocks) * 512
			return nil
		})
		if err != nil {
			return r, err
		}
		if boundaries[path] {
			continue
		}
		label := strings.Map(func(c rune) rune {
			if !unicode.IsPrint(c) {
				return '?'
			}
			return c
		}, e.Name())
		r.Largest = append(r.Largest, p.DiskItem{Label: "~/" + label, Bytes: size})
		r.Bytes += size
		r.Count++
	}
	r.Largest = diskTop(r.Largest)
	return r, nil
}
