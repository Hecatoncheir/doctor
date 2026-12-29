package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Hecatoncheir/doctor/internal/catalog"
	"github.com/Hecatoncheir/doctor/internal/wasm"
)

type File struct {
	ID, Name, Version string
	URL, Revision     string
	Data              []byte
	Module            *wasm.Module
}

func Validate(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("нужен URL без учётных данных, параметров и фрагмента")
	}
	if u.Scheme == "https" && u.Hostname() != "" {
		return nil
	}
	if u.Scheme == "file" && u.Host == "" && filepath.IsAbs(u.Path) {
		return nil
	}
	return fmt.Errorf("допустимы https:// и локальный file:///")
}

func Fetch(ctx context.Context, raw string, c *catalog.Catalog) ([]File, error) {
	if err := Validate(raw); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	dir, err := os.MkdirTemp("", "doctor-git-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	run := func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_ALLOW_PROTOCOL="+strings.SplitN(raw, ":", 2)[0], "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
		cmd.WaitDelay = time.Second
		return cmd.Output()
	}
	if _, err = run("clone", "--bare", "--depth=1", "--no-local", "--no-tags", "--template=", "--", raw, "repo"); err != nil {
		return nil, fmt.Errorf("не удалось клонировать репозиторий: %w", err)
	}
	revision, err := run("-C", "repo", "rev-parse", "HEAD")
	if err != nil {
		return nil, err
	}
	list, err := run("-C", "repo", "ls-tree", "-rlz", "HEAD")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var files []File
	total := 0
	for item := range bytes.SplitSeq(list, []byte{0}) {
		meta, name, ok := strings.Cut(string(item), "\t")
		if !ok || !strings.HasSuffix(name, ".wasm") {
			continue
		}
		f := strings.Fields(meta)
		if len(f) != 4 || (f[0] != "100644" && f[0] != "100755") {
			continue
		}
		size, err := strconv.Atoi(f[3])
		if err != nil || size < 0 || size > wasm.MaxBytes || total+size > 64<<20 || len(files) >= 32 {
			return nil, fmt.Errorf("превышен лимит размера или числа модулей")
		}
		total += size
		blob, err := run("-C", "repo", "cat-file", "blob", f[2])
		if err != nil {
			return nil, err
		}
		m, err := c.Inspect(ctx, blob)
		if err != nil {
			return nil, fmt.Errorf("%q: %w", name, err)
		}
		if seen[m.ID] {
			return nil, fmt.Errorf("повторный модуль %s", m.ID)
		}
		seen[m.ID] = true
		files = append(files, File{ID: m.ID, Name: m.Name, Version: m.Version, Data: blob, Module: m, URL: raw, Revision: strings.TrimSpace(string(revision))})
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("в HEAD нет готовых файлов .wasm")
	}
	return files, nil
}

func Save(dir string, files []File) (err error) {
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	var created []string
	defer func() {
		if err != nil {
			for _, path := range created {
				root.Remove(path)
			}
		}
	}()
	for _, file := range files {
		category, _, _ := strings.Cut(file.ID, ".")
		if err = root.MkdirAll(category, 0700); err != nil {
			return err
		}
		path := relative(file.ID)
		meta, err := json.Marshal(file.source())
		if err != nil {
			return err
		}
		if err = writeNew(root, path+".doctor.json", meta); err != nil {
			return err
		}
		created = append(created, path+".doctor.json")
		if err = writeNew(root, path, file.Data); err != nil {
			return err
		}
		created = append(created, path)
	}
	return nil
}
