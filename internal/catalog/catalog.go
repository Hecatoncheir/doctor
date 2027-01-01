package catalog

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/Hecatoncheir/doctor/internal/host"
	"github.com/Hecatoncheir/doctor/internal/wasm"
)

type Entry struct {
	*wasm.Module
	Source  string `json:"source"`
	Builtin bool   `json:"builtin"`
}

type Catalog struct {
	Engine  *wasm.Engine
	Entries []Entry
	Errors  []string
}

func (c *Catalog) Inspect(ctx context.Context, data []byte) (*wasm.Module, error) {
	m, err := c.Engine.Load(ctx, data)
	if err != nil {
		return nil, err
	}
	if err = c.validate(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (c *Catalog) validate(m *wasm.Module) error {
	for _, name := range m.Requires {
		if err := host.ValidateSource(m.Manifest, name); err != nil {
			return err
		}
	}
	for _, existing := range c.Entries {
		if existing.ID == m.ID {
			return fmt.Errorf("повторный ID %s, уже загружен из %s", m.ID, existing.Source)
		}
	}
	return nil
}

func (c *Catalog) Scan(ctx context.Context, files fs.FS, base string, builtin bool) {
	var paths []string
	err := fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			c.Errors = append(c.Errors, err.Error())
			return fs.SkipDir
		}
		if d.Type().IsRegular() && strings.HasSuffix(path, ".wasm") {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		c.Errors = append(c.Errors, err.Error())
		return
	}

	// Описания загружаются параллельно, разрешение конфликтов всегда
	// следует порядку путей. В памяти остаются только манифесты.
	type result struct {
		modules []*wasm.Module
		err     error
	}
	results := make([]result, len(paths))
	var group sync.WaitGroup
	queue := make(chan int)
	for range min(len(paths), 4) {
		group.Go(func() {
			for i := range queue {
				results[i].modules, results[i].err = c.load(ctx, files, paths[i], builtin)
			}
		})
	}
	for i := range paths {
		if ctx.Err() != nil {
			break
		}
		queue <- i
	}
	close(queue)
	group.Wait()
	if ctx.Err() != nil {
		c.Errors = append(c.Errors, ctx.Err().Error())
		return
	}
	for i, r := range results {
		source := filepath.Join(base, paths[i])
		if r.err != nil {
			c.Errors = append(c.Errors, fmt.Sprintf("%q: %v", source, r.err))
			continue
		}
		for _, m := range r.modules {
			if err := c.validate(m); err != nil {
				c.Errors = append(c.Errors, fmt.Sprintf("%q: %v", source, err))
				continue
			}
			c.Entries = append(c.Entries, Entry{m, source, builtin})
		}
	}
}

func (c *Catalog) load(ctx context.Context, files fs.FS, path string, builtin bool) ([]*wasm.Module, error) {
	if builtin && path == "builtin/official.wasm" {
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return nil, err
		}
		return c.Engine.Bundle(ctx, data)
	}
	m, err := c.Engine.LoadFile(ctx, files, path)
	if err != nil {
		return nil, err
	}
	return []*wasm.Module{m}, nil
}

// AddBundle вызывается только после сверки с SHA-256, встроенной в Doctor.
func (c *Catalog) AddBundle(ctx context.Context, data []byte, source string) error {
	modules, err := c.Engine.Bundle(ctx, data)
	if err != nil {
		return err
	}
	before := len(c.Entries)
	for _, m := range modules {
		if err := c.validate(m); err != nil {
			c.Entries = c.Entries[:before]
			return err
		}
		c.Entries = append(c.Entries, Entry{m, source, true})
	}
	return nil
}

func (c *Catalog) Directory(ctx context.Context, path string) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return
	}
	c.Scan(ctx, os.DirFS(path), path, false)
}
