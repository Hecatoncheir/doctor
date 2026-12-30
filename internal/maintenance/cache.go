package maintenance

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

func (size CacheSize) String() string {
	if size.Bytes < 1<<20 {
		return fmt.Sprintf("архивов %d · %d байт", size.Archives, size.Bytes)
	}
	if size.Bytes < 1<<30 {
		return fmt.Sprintf("архивов %d · %.2f МиБ", size.Archives, float64(size.Bytes)/(1<<20))
	}
	return fmt.Sprintf("архивов %d · %.2f ГиБ", size.Archives, float64(size.Bytes)/(1<<30))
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

func (s System) summary(ctx context.Context) (Plan, error) {
	c := &Cleanup{Sources: map[string]CacheSize{}}
	seen := map[string]bool{}
	p := Plan{Cleanup: c}
	for _, scope := range []string{"cache", "yay"} {
		args, err := cacheArgs(scope)
		if err != nil {
			return Plan{}, err
		}
		name := "pacman"
		if scope == "yay" {
			name = "yay"
		}
		var size CacheSize
		if len(args) > 0 {
			data, err := s.Read(ctx, "paccache", append([]string{"-d", "-vv", "-z"}, args...)...)
			if err != nil {
				return Plan{}, fmt.Errorf("%s: %w", name, err)
			}
			size, err = measure(data, seen)
			if err != nil {
				return Plan{}, fmt.Errorf("%s: %w", name, err)
			}
		}
		c.Sources[name] = size
		c.Total.Archives += size.Archives
		c.Total.Bytes += size.Bytes
		p.Details = append(p.Details, name+" · "+size.String())
	}
	p.Title = "Оценка очистки кешей · " + c.Total.String()
	return p, nil
}

func measure(data string, seen map[string]bool) (CacheSize, error) {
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
		if !strings.HasSuffix(path, ".sig") {
			size.Archives++
		}
		size.Bytes += info.Size()
	}
	return size, nil
}
