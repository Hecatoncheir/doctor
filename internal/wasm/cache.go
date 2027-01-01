package wasm

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// LoadFile не удерживает в памяти все образы каталога. Проверка получает
// ровно тот образ, чьё описание было принято при сканировании.
func (e *Engine) LoadFile(ctx context.Context, files fs.FS, name string) (*Module, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := readImage(files, name)
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256(data)
	path := manifestPath(hash)
	m := &Module{}
	if !readManifest(path, &m.Manifest) {
		manifest, err := describe(ctx, data)
		if err != nil {
			return nil, err
		}
		m.Manifest = manifest
		cacheManifest(path, manifest)
	}
	m.external = func() ([]byte, error) {
		image, err := readImage(files, name)
		if err != nil {
			return nil, err
		}
		if sha256.Sum256(image) != hash {
			return nil, errors.New("модуль изменился после загрузки каталога, перезапустите Doctor")
		}
		return image, nil
	}
	return m, nil
}

func readImage(files fs.FS, name string) ([]byte, error) {
	info, err := fs.Lstat(files, name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > MaxBytes {
		return nil, errors.New("нужен обычный файл WASM до 16 МиБ")
	}
	f, err := files.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if len(data) > MaxBytes {
		return nil, errors.New("размер превышает 16 МиБ")
	}
	return data, err
}

func manifestPath(hash [32]byte) string {
	root, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(root, "doctor", "manifests", fmt.Sprintf("v%d-workstation1", p.API), fmt.Sprintf("%x.json", hash))
}

func readManifest(path string, m *p.Manifest) bool {
	if path == "" {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxOutput+1))
	return err == nil && len(data) <= maxOutput && json.Unmarshal(data, m) == nil && validate(*m) == nil
}

func cacheManifest(path string, m p.Manifest) {
	if path == "" {
		return
	}
	dir := filepath.Dir(path)
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	tmp, err := os.CreateTemp(dir, ".manifest-")
	if err != nil {
		return
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(m)
	if closeErr := tmp.Close(); err == nil && closeErr == nil {
		_ = os.Rename(tmp.Name(), path)
	}
}
