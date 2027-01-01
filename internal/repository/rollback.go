package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/Hecatoncheir/doctor/internal/catalog"
	"github.com/Hecatoncheir/doctor/internal/wasm"
)

func Backups(dir string, c *catalog.Catalog) []string {
	var ids []string
	for _, entry := range c.Entries {
		path := filepath.Join(dir, relative(entry.ID))
		if entry.Builtin || path != filepath.Clean(entry.Source) {
			continue
		}
		if info, err := os.Lstat(path + ".bak"); err == nil && info.Mode().IsRegular() {
			ids = append(ids, entry.ID)
		}
	}
	return ids
}

func backup(root *os.Root, id string) (Source, []byte, error) {
	path := relative(id)
	var source Source
	raw, err := root.ReadFile(path + ".doctor.json.bak")
	if err != nil {
		return source, nil, err
	}
	if err = json.Unmarshal(raw, &source); err != nil {
		return source, nil, err
	}
	info, err := root.Lstat(path + ".bak")
	if err != nil || !info.Mode().IsRegular() || info.Size() > wasm.MaxBytes {
		return source, nil, fmt.Errorf("резервная копия %s недоступна", id)
	}
	data, err := root.ReadFile(path + ".bak")
	if err != nil || digest(data) != source.SHA256 {
		return source, nil, fmt.Errorf("повреждена резервная копия %s", id)
	}
	return source, data, verifySignature(source.URL, data, source.Publisher, source.Signature)
}

// Rollback проверяет сохранённый образ через тот же изолированный describe,
// что и при установке. Сеть и доступ к репозиторию не нужны.
func Rollback(ctx context.Context, dir string, c *catalog.Catalog, id string) (Update, error) {
	var u Update
	if !slices.Contains(Backups(dir, c), id) {
		return u, fmt.Errorf("нет резервной копии для %q", id)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return u, err
	}
	defer root.Close()
	current, err := readSource(root, relative(id))
	if err != nil {
		return u, err
	}
	if err = verify(root, id, current); err != nil {
		return u, err
	}
	old, data, err := backup(root, id)
	if err != nil {
		return u, err
	}
	if old.URL != current.URL || old.Publisher != current.Publisher || !revisionPattern.MatchString(old.Revision) {
		return u, fmt.Errorf("источник резервной копии не совпадает с текущим")
	}
	clean := catalog.Catalog{Engine: c.Engine}
	m, err := clean.Inspect(ctx, data)
	if err != nil {
		return u, err
	}
	if m.ID != id || m.Version != old.Version {
		return u, fmt.Errorf("описание резервной копии не совпадает с сохранёнными данными")
	}
	next := File{ID: id, Name: m.Name, Version: old.Version, URL: old.URL, Revision: old.Revision, Data: data, Publisher: old.Publisher, Signature: old.Signature, Module: m}
	return Update{ID: id, Current: current, Next: next, rollback: true}, nil
}
