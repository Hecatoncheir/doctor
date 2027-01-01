package maintenance

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/presentation"
	"github.com/Hecatoncheir/doctor/internal/reclaim"
)

// CacheSize учитывает размер файлов подписей, но считает только архивы.
type CacheSize struct {
	Archives int   `json:"archives"`
	Bytes    int64 `json:"bytes"`
}

type Cleanup struct {
	Total   CacheSize            `json:"total"`
	Sources map[string]CacheSize `json:"sources"`
}

func (size CacheSize) Volume(style presentation.Style) string {
	switch {
	case size.Bytes < 1<<20:
		return fmt.Sprintf("%d %s", size.Bytes, style.Text("bytes"))
	case size.Bytes < 1<<30:
		return fmt.Sprintf("%.2f %s", float64(size.Bytes)/(1<<20), style.Text("mib"))
	default:
		return fmt.Sprintf("%.2f %s", float64(size.Bytes)/(1<<30), style.Text("gib"))
	}
}

func (size CacheSize) describe(style presentation.Style) string {
	return fmt.Sprintf("%s %d · %s", style.Text("archive.count"), size.Archives, size.Volume(style))
}

func cacheArgs(scope string) ([]string, error) {
	args := []string{"-k", "1", "--nocolor"}
	if scope != "yay" {
		return args, nil
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(base, "yay")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			args = append(args, "-c", filepath.Join(dir, entry.Name()))
		}
	}
	if len(args) == 3 {
		return nil, nil
	}
	return args, nil
}

func cacheName(scope string) string {
	if scope == "yay" {
		return "yay"
	}
	return "pacman"
}

func (s System) summary(ctx context.Context) (Plan, error) {
	c := &Cleanup{Sources: map[string]CacheSize{}}
	seen := map[string]bool{}
	p := Plan{Cleanup: c, Files: reclaim.Files{}}
	for _, scope := range []string{"cache", "yay"} {
		args, err := cacheArgs(scope)
		if err != nil {
			return Plan{}, err
		}
		name := cacheName(scope)
		var size CacheSize
		if len(args) > 0 {
			data, err := s.Read(ctx, "paccache", append([]string{"-d", "-vv", "-z"}, args...)...)
			if err != nil {
				return Plan{}, fmt.Errorf("%s: %w", name, err)
			}
			size, err = measure(data, seen, func(_ string, info os.FileInfo) { p.Files.Add(name, info) })
			if err != nil {
				return Plan{}, fmt.Errorf("%s: %w", name, err)
			}
		}
		c.Sources[name] = size
		c.Total.Archives += size.Archives
		c.Total.Bytes += size.Bytes
		p.Details = append(p.Details, name+" · "+size.describe(s.Style))
	}
	p.Title = s.Style.Text("cache.summary") + " · " + c.Total.describe(s.Style)
	return p, nil
}

func measure(data string, seen map[string]bool, visit func(string, os.FileInfo)) (CacheSize, error) {
	var size CacheSize
	if strings.HasPrefix(data, "==> no candidate packages found") {
		return size, nil
	}
	// При -vv -z между заголовком и итогом идут абсолютные пути с разделителем NUL.
	_, body, ok := strings.Cut(data, "\n")
	paths := strings.Split(body, "\x00")
	if !ok || len(paths) < 2 {
		return size, fmt.Errorf("не удалось разобрать список paccache")
	}
	for _, path := range paths[:len(paths)-1] {
		if !filepath.IsAbs(path) {
			return size, fmt.Errorf("ожидался абсолютный путь paccache")
		}
		path = filepath.Clean(path)
		if seen[path] {
			continue
		}
		info, err := os.Lstat(path)
		if err != nil {
			return size, err
		}
		if !info.Mode().IsRegular() {
			return size, fmt.Errorf("ожидался обычный файл %q", path)
		}
		seen[path] = true
		visit(path, info)
		if !strings.HasSuffix(path, ".sig") {
			size.Archives++
		}
		size.Bytes += info.Size()
	}
	return size, nil
}
