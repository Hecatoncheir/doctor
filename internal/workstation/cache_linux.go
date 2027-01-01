package workstation

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/Hecatoncheir/doctor/internal/reclaim"
)

type location struct {
	id, path string
	allow    *regexp.Regexp
}

var caches = map[string][]location{
	"dev": {
		{"go", ".cache/go-build", regexp.MustCompile(`^[0-9a-f]{2}/[0-9a-f]{64}-[ad]$`)},
		{"pip", ".cache/pip/wheels", regexp.MustCompile(`^[0-9a-f/]+/[^/]+\.whl$`)},
		{"npm", ".npm/_cacache", nil}, {"gradle", ".gradle/caches", nil}, {"cargo", ".cargo/registry/cache", nil}, {"maven", ".m2/repository", nil},
	},
	"shaders": {
		{"steam", ".local/share/Steam/steamapps/shadercache", regexp.MustCompile(`^[0-9]+/fozpipelinesv[0-9]+/[^/]+\.foz$`)},
		{"mesa", ".cache/mesa_shader_cache", regexp.MustCompile(`^[0-9a-f]{2}/[0-9a-f]{38}$`)},
		{"nvidia", ".cache/nvidia/GLCache", nil},
	},
	"models": {
		{"huggingface", ".cache/huggingface/hub", nil}, {"torch", ".cache/torch", nil}, {"ollama", ".ollama/models/blobs", nil}, {"gguf", ".cache/llama.cpp", nil},
	},
}

type inode struct{ dev, ino uint64 }
type candidate struct {
	key          inode
	bytes, mtime int64
}
type scan struct {
	eligible reclaim.Files
	root     *os.Root
	seen     map[inode]bool
	files    map[string]candidate
	sizes    map[int64][]string
	data     Data
	cutoff   time.Time
	count    int
}

func inspect(ctx context.Context, home, group string, ids []string, cutoff time.Time) (scan, error) {
	s := scan{eligible: reclaim.Files{}, seen: map[inode]bool{}, files: map[string]candidate{}, sizes: map[int64][]string{}, data: newData(), cutoff: cutoff}
	root, err := os.OpenRoot(home)
	if err != nil {
		return s, err
	}
	defer root.Close()
	s.root = root
	for _, loc := range caches[group] {
		if len(ids) != 0 && !slices.Contains(ids, loc.id) {
			continue
		}
		err = s.walk(ctx, loc)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			if len(ids) > 0 || ctx.Err() != nil {
				return s, err
			}
			s.data.Missing = append(s.data.Missing, loc.id)
		}
	}
	return s, nil
}

func directory(root *os.Root, name string) (uint64, error) {
	var current string
	var dev uint64
	for _, part := range strings.Split(name, "/") {
		current = filepath.Join(current, part)
		entry, err := root.Lstat(current)
		if err != nil {
			return 0, err
		}
		if !entry.IsDir() {
			return 0, fmt.Errorf("ожидался каталог без ссылок %s", current)
		}
		dev = entry.Sys().(*syscall.Stat_t).Dev
	}
	return dev, nil
}

func (s *scan) walk(ctx context.Context, loc location) error {
	dev, err := directory(s.root, loc.path)
	if err != nil {
		return err
	}
	s.data.Present[loc.id] = true
	return fs.WalkDir(s.root.FS(), loc.path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		s.count++
		if s.count > 300000 {
			return errors.New("превышен лимит обхода")
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		stat := info.Sys().(*syscall.Stat_t)
		if stat.Dev != dev {
			return fs.SkipDir
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		key := inode{stat.Dev, stat.Ino}
		if s.seen[key] {
			return nil
		}
		s.seen[key] = true
		s.data.Values[loc.id+".bytes"] += info.Size()
		s.data.Values["total.bytes"] += info.Size()
		if loc.id == "torch" || loc.id == "huggingface" || loc.id == "gguf" || loc.id == "ollama" {
			if info.Size() >= 1<<20 {
				s.sizes[info.Size()] = append(s.sizes[info.Size()], path)
			}
		}
		rel := strings.TrimPrefix(path, loc.path+"/")
		if loc.allow != nil && stat.Nlink == 1 && info.ModTime().Before(s.cutoff) && loc.allow.MatchString(rel) {
			s.eligible.Add(loc.id, info)
			s.files[path] = candidate{key, info.Size(), info.ModTime().UnixNano()}
			s.data.Values[loc.id+".eligible"] += info.Size()
		}
		return nil
	})
}

func (s *scan) duplicates(ctx context.Context, home string) error {
	root, err := os.OpenRoot(home)
	if err != nil {
		return err
	}
	defer root.Close()
	var total int64
	for size, paths := range s.sizes {
		if len(paths) < 2 {
			continue
		}
		seen := map[string]bool{}
		for _, path := range paths {
			if size > 64<<30-total {
				return errors.New("превышен лимит чтения моделей 64 ГиБ")
			}
			total += size
			sum, err := fileDigest(ctx, root, path, size)
			if err != nil {
				return err
			}
			if seen[sum] {
				s.data.Values["duplicates"]++
				s.data.Values["duplicate.bytes"] += size
			}
			seen[sum] = true
		}
	}
	return nil
}

func fileDigest(ctx context.Context, root *os.Root, path string, size int64) (string, error) {
	f, err := root.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() != size {
		return "", errors.New("файл модели изменился")
	}
	h := sha256.New()
	for size > 0 {
		if err = ctx.Err(); err != nil {
			return "", err
		}
		n, err := io.CopyN(h, f, min(size, 4<<20))
		if err != nil {
			return "", err
		}
		size -= n
	}
	return string(h.Sum(nil)), nil
}

func Plan(ctx context.Context, group string, ids []string) (Cleanup, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Cleanup{}, err
	}
	return cleanup(ctx, home, group, ids)
}

func cleanup(ctx context.Context, home, group string, ids []string) (Cleanup, error) {
	if group != "dev" && group != "shaders" {
		return Cleanup{}, errors.New("неизвестный кеш")
	}
	for _, id := range ids {
		if !slices.ContainsFunc(caches[group], func(l location) bool { return l.id == id && l.allow != nil }) {
			return Cleanup{}, fmt.Errorf("очистка %q не поддерживается", id)
		}
	}
	cutoff := time.Now().Add(-30 * 24 * time.Hour)
	before, err := inspect(ctx, home, group, ids, cutoff)
	if err != nil {
		return Cleanup{}, err
	}
	plan := Cleanup{Files: before.eligible}
	for _, l := range caches[group] {
		if l.allow != nil && (len(ids) == 0 || slices.Contains(ids, l.id)) {
			plan.Details = append(plan.Details, fmt.Sprintf("%s · ~/%s · %d B", l.id, l.path, before.data.Values[l.id+".eligible"]))
		}
	}
	if len(ids) == 0 || len(before.files) == 0 {
		return plan, nil
	}
	plan.Details = append(plan.Details, fmt.Sprintf("%d · 30 d", len(before.files)))
	plan.Apply = func(ctx context.Context) error {
		now, err := inspect(ctx, home, group, ids, cutoff)
		if err != nil {
			return err
		}
		if !maps.Equal(before.files, now.files) {
			return errors.New("список файлов изменился, повторите просмотр")
		}
		return remove(ctx, home, before.files)
	}
	return plan, nil
}

func remove(ctx context.Context, home string, files map[string]candidate) error {
	root, err := os.OpenRoot(home)
	if err != nil {
		return err
	}
	defer root.Close()
	for path, want := range files {
		if err = ctx.Err(); err != nil {
			return err
		}
		if _, err = directory(root, filepath.Dir(path)); err != nil {
			return err
		}
		info, err := root.Lstat(path)
		if err != nil {
			return err
		}
		st := info.Sys().(*syscall.Stat_t)
		if !info.Mode().IsRegular() || st.Nlink != 1 || (candidate{inode{st.Dev, st.Ino}, info.Size(), info.ModTime().UnixNano()}) != want {
			return errors.New("файл кеша изменился")
		}
		if err = root.Remove(path); err != nil {
			return err
		}
		if _, err = root.Lstat(path); !os.IsNotExist(err) {
			return errors.New("не удалось подтвердить очистку кеша")
		}
	}
	return nil
}
