package repository

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/catalog"
	"golang.org/x/mod/semver"
)

type Source struct {
	URL       string `json:"url"`
	Revision  string `json:"revision"`
	Version   string `json:"version"`
	SHA256    string `json:"sha256"`
	Publisher string `json:"publisher,omitempty"`
	Signature string `json:"signature,omitempty"`
}

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func (f File) source() Source {
	return Source{URL: f.URL, Revision: f.Revision, Version: f.Version, SHA256: digest(f.Data), Publisher: f.Publisher, Signature: f.Signature}
}

func relative(id string) string {
	group, _, _ := strings.Cut(id, ".")
	return filepath.Join(group, id+".wasm")
}

func readSource(root *os.Root, path string) (Source, error) {
	var s Source
	data, err := root.ReadFile(path + ".doctor.json")
	if err != nil {
		return s, err
	}
	if err = json.Unmarshal(data, &s); err != nil {
		return s, err
	}
	return s, Validate(s.URL)
}

type Update struct {
	ID       string
	Current  Source
	Next     File
	rollback bool
}

func (u Update) Description() string {
	return fmt.Sprintf("%s · %s → %s · %s · %s", u.ID, u.Current.Version, u.Next.Version, u.Next.URL, u.Next.Revision)
}

func verify(root *os.Root, id string, expected Source) error {
	path := relative(id)
	s, err := readSource(root, path)
	if err != nil {
		return err
	}
	data, err := root.ReadFile(path)
	if err != nil {
		return err
	}
	if s != expected || digest(data) != s.SHA256 {
		return fmt.Errorf("%s изменён локально, замена отменена", id)
	}
	return verifySignature(s.URL, data, s.Publisher, s.Signature)
}

func findNext(ctx context.Context, c *catalog.Catalog, cache map[string][]File, id string, s Source) (File, error) {
	files, ok := cache[s.URL]
	if !ok {
		var err error
		files, err = Fetch(ctx, s.URL, &catalog.Catalog{Engine: c.Engine})
		if err != nil {
			return File{}, err
		}
		cache[s.URL] = files
	}
	for _, file := range files {
		if file.ID == id {
			return file, nil
		}
	}
	return File{}, fmt.Errorf("%s отсутствует в источнике", id)
}

func Updates(ctx context.Context, dir string, c *catalog.Catalog, filter string) ([]Update, []string, error) {
	var updates []Update
	var notes []string
	var failures []error
	root, err := os.OpenRoot(dir)
	if os.IsNotExist(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	defer root.Close()
	cache := map[string][]File{}
	for _, e := range c.Entries {
		if e.Builtin || filter != "" && e.ID != filter {
			continue
		}
		path := relative(e.ID)
		if filepath.Clean(e.Source) != filepath.Join(dir, path) {
			continue
		}
		s, err := readSource(root, path)
		if os.IsNotExist(err) {
			continue
		}
		if err == nil {
			err = verify(root, e.ID, s)
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", e.ID, err))
			continue
		}
		if _, pin, pinned := strings.Cut(s.URL, "#"); pinned {
			notes = append(notes, fmt.Sprintf("%s · зафиксирована ревизия %s", e.ID, pin))
			continue
		}
		next, err := findNext(ctx, c, cache, e.ID, s)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		oldV := "v" + strings.TrimPrefix(s.Version, "v")
		newV := "v" + strings.TrimPrefix(next.Version, "v")
		switch {
		case !semver.IsValid(oldV) || !semver.IsValid(newV):
			failures = append(failures, fmt.Errorf("%s: версия не соответствует SemVer", e.ID))
		case semver.Compare(newV, oldV) > 0:
			updates = append(updates, Update{ID: e.ID, Current: s, Next: next})
		case semver.Compare(newV, oldV) == 0 && digest(next.Data) != s.SHA256:
			failures = append(failures, fmt.Errorf("%s: файл изменился без повышения версии", e.ID))
		default:
			notes = append(notes, fmt.Sprintf("%s · %s · новой версии нет", e.ID, s.Version))
		}
	}
	return updates, notes, errors.Join(failures...)
}

// Apply заменяет только проверенный файл. Старая пара сохраняется для восстановления.
func (u Update) Apply(dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := verify(root, u.ID, u.Current); err != nil {
		return err
	}
	if u.rollback {
		old, _, err := backup(root, u.ID)
		if err != nil {
			return err
		}
		if old != u.Next.source() {
			return fmt.Errorf("резервная копия изменилась после предварительного просмотра")
		}
	}
	if u.Next.ID != u.ID || u.Next.URL != u.Current.URL {
		return fmt.Errorf("подмена модуля или источника")
	}
	if err := verifySignature(u.Next.URL, u.Next.Data, u.Next.Publisher, u.Next.Signature); err != nil {
		return err
	}
	path := relative(u.ID)
	meta := path + ".doctor.json"
	data, err := json.Marshal(u.Next.source())
	if err != nil {
		return err
	}
	if err = writeNew(root, path+".new", u.Next.Data); err != nil {
		return err
	}
	defer root.Remove(path + ".new")
	if err = writeNew(root, meta+".new", data); err != nil {
		return err
	}
	defer root.Remove(meta + ".new")
	if err = root.Rename(path, path+".bak"); err != nil {
		return err
	}
	if err = root.Rename(meta, meta+".bak"); err != nil {
		return errors.Join(err, root.Rename(path+".bak", path))
	}
	if err = root.Rename(path+".new", path); err == nil {
		err = root.Rename(meta+".new", meta)
	}
	if err == nil {
		err = verify(root, u.ID, u.Next.source())
	}
	if err != nil {
		return errors.Join(err, root.Rename(path+".bak", path), root.Rename(meta+".bak", meta))
	}
	return nil
}

func writeNew(root *os.Root, path string, data []byte) error {
	f, err := root.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	err = errors.Join(err, f.Close())
	if err != nil {
		root.Remove(path)
	}
	return err
}

// Track добавляет метаданные старой установки только при точном совпадении файла.
func Track(dir string, f File, save bool) error {
	if err := verifySignature(f.URL, f.Data, f.Publisher, f.Signature); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	path := relative(f.ID)
	b, err := root.ReadFile(path)
	if err != nil {
		return err
	}
	if digest(b) != digest(f.Data) {
		return fmt.Errorf("содержимое %s отличается от репозитория", f.ID)
	}
	meta := path + ".doctor.json"
	if _, err = root.Lstat(meta); !os.IsNotExist(err) {
		return fmt.Errorf("метаданные %s уже существуют или недоступны", f.ID)
	}
	if !save {
		return nil
	}
	data, err := json.Marshal(f.source())
	if err != nil {
		return err
	}
	return writeNew(root, meta, data)
}
