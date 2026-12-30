package catalog

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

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
	err := fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			c.Errors = append(c.Errors, err.Error())
			return fs.SkipDir
		}
		if !d.Type().IsRegular() || !strings.HasSuffix(path, ".wasm") {
			return nil
		}
		source := filepath.Join(base, path)
		if err := c.add(ctx, files, path, source, builtin); err != nil {
			c.Errors = append(c.Errors, fmt.Sprintf("%q: %v", source, err))
		}
		return nil
	})
	if err != nil {
		c.Errors = append(c.Errors, err.Error())
	}
}

func (c *Catalog) add(ctx context.Context, files fs.FS, path, source string, builtin bool) error {
	file, err := files.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	if builtin && path == "builtin/official.wasm" {
		data, err := io.ReadAll(file)
		if err != nil {
			return err
		}
		modules, err := c.Engine.Bundle(ctx, data)
		if err != nil {
			return err
		}
		for _, m := range modules {
			if err = c.validate(m); err != nil {
				return err
			}
			c.Entries = append(c.Entries, Entry{m, source, true})
		}
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(file, wasm.MaxBytes+1))
	if err != nil {
		return err
	}
	m, err := c.Inspect(ctx, data)
	if err != nil {
		return err
	}
	c.Entries = append(c.Entries, Entry{m, source, builtin})
	return nil
}

func (c *Catalog) Directory(ctx context.Context, path string) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return
	}
	c.Scan(ctx, os.DirFS(path), path, false)
}
