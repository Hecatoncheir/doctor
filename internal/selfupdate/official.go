package selfupdate

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"golang.org/x/mod/semver"
)

const maxBundle = 32 << 20

// Bundle хранит эталонную сумму из исполняемого файла конкретного выпуска.
// Никакой внешний каталог модулей не может менять ожидаемый хеш.
type Bundle struct {
	Tag, Hash, Path string
}

func (b Bundle) URL() string {
	return downloads + b.Tag + "/official.wasm"
}

func (b Bundle) verified(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxBundle+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > maxBundle || fmt.Sprintf("%x", sha256.Sum256(data)) != b.Hash {
		return nil, fmt.Errorf("контрольная сумма официальных проверок не совпадает с версией %s", b.Tag)
	}
	return data, nil
}

func (b Bundle) Read() ([]byte, error) {
	f, err := os.Open(b.Path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return b.verified(f)
}

func (b Bundle) Install(ctx context.Context) error {
	if !semver.IsValid(b.Tag) || len(b.Hash) != 64 {
		return fmt.Errorf("нужна минимальная сборка из выпуска")
	}
	res, err := get(ctx, b.URL())
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("загрузка официальных проверок: %s", res.Status)
	}
	data, err := b.verified(res.Body)
	if err != nil {
		return err
	}
	dir := filepath.Dir(b.Path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".official-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return os.Rename(file.Name(), b.Path)
}
