package repository

import (
	"bytes"
	"context"
	"encoding/hex"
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
	ID, Name, Version    string
	URL, Revision        string
	Data                 []byte
	Module               *wasm.Module
	Publisher, Signature string
}

func Validate(raw string) error {
	base, pin, pinned := strings.Cut(raw, "#")
	if pinned && !revisionPattern.MatchString(pin) {
		return fmt.Errorf("после # нужен полный хеш коммита Git")
	}
	u, err := url.Parse(base)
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
	base, pin, pinned := strings.Cut(raw, "#")
	key, err := trustedKey(base)
	if err != nil {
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
	if _, err = run("clone", "--bare", "--depth=1", "--no-local", "--no-tags", "--template=", "--", base, "repo"); err != nil {
		return nil, fmt.Errorf("не удалось клонировать репозиторий: %w", err)
	}
	ref := "HEAD"
	if pinned {
		if _, err = run("-C", "repo", "fetch", "--no-tags", "--depth=1", "origin", pin); err != nil {
			return nil, fmt.Errorf("ревизия %s недоступна: %w", pin, err)
		}
		ref = "FETCH_HEAD"
	}
	revision, err := run("-C", "repo", "rev-parse", ref+"^{commit}")
	if err != nil {
		return nil, err
	}
	commit := strings.TrimSpace(string(revision))
	if pinned && commit != pin {
		return nil, fmt.Errorf("не совпала ревизия Git")
	}
	return inspectTree(ctx, c, run, raw, commit, key)
}

func inspectTree(ctx context.Context, c *catalog.Catalog, run func(...string) ([]byte, error), raw, commit string, key []byte) ([]File, error) {
	list, err := run("-C", "repo", "ls-tree", "-rlz", commit)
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
		signature, err := signatureFor(run, commit, name, key, blob)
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
		files = append(files, File{ID: m.ID, Name: m.Name, Version: m.Version, Data: blob, Module: m, URL: raw, Revision: commit, Publisher: hex.EncodeToString(key), Signature: signature})
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("в выбранной ревизии нет готовых файлов .wasm")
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
		if err = verifySignature(file.URL, file.Data, file.Publisher, file.Signature); err != nil {
			return err
		}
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
