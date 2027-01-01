// Package selfupdate получает только стабильные выпуски Doctor и проверяет их файлы.
package selfupdate

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

const latest = "https://api.github.com/repos/Hecatoncheir/doctor/releases/latest"
const downloads = "https://github.com/Hecatoncheir/doctor/releases/download/"

type Asset struct {
	Name   string `json:"name"`
	Digest string `json:"digest"`
	URL    string `json:"browser_download_url"`
}
type Release struct {
	Tag        string  `json:"tag_name"`
	Prerelease bool    `json:"prerelease"`
	Draft      bool    `json:"draft"`
	Assets     []Asset `json:"assets"`
}

func assetName(variant string) string {
	name := variant + "-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
}

func (r Release) choose(current, variant string) (Asset, error) {
	if r.Draft || r.Prerelease || !semver.IsValid(r.Tag) || semver.Prerelease(r.Tag) != "" || semver.Canonical(r.Tag) != r.Tag {
		return Asset{}, fmt.Errorf("неверная версия выпуска %q", r.Tag)
	}
	if current != "dev" && !semver.IsValid(current) {
		return Asset{}, fmt.Errorf("неизвестная версия Doctor %q", current)
	}
	if current != "dev" && semver.Compare(current, r.Tag) >= 0 {
		return Asset{}, nil
	}
	name := assetName(variant)
	for _, a := range r.Assets {
		if a.Name != name {
			continue
		}
		if a.URL != downloads+r.Tag+"/"+name || len(a.Digest) != 71 || !strings.HasPrefix(a.Digest, "sha256:") {
			return Asset{}, fmt.Errorf("неверный адрес или нет SHA-256 для %s", name)
		}
		return a, nil
	}
	return Asset{}, fmt.Errorf("в выпуске %s нет %s", r.Tag, name)
}

func get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	client := http.Client{Timeout: 90 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 4 || r.URL.Scheme != "https" {
			return fmt.Errorf("запрещено перенаправление")
		}
		return nil
	}}
	return client.Do(req)
}

func Check(ctx context.Context, current, variant string) (string, Asset, error) {
	res, err := get(ctx, latest)
	if err != nil {
		return "", Asset{}, err
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		return "", Asset{}, nil
	}
	if res.StatusCode != 200 {
		return "", Asset{}, fmt.Errorf("GitHub Releases: %s", res.Status)
	}
	var r Release
	if err = json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&r); err != nil {
		return "", Asset{}, err
	}
	a, err := r.choose(current, variant)
	return r.Tag, a, err
}

func (a Asset) Apply(ctx context.Context, path string) error {
	res, err := get(ctx, a.URL)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("скачивание Doctor: %s", res.Status)
	}
	return replace(path, res.Body, a.Digest)
}

func replace(path string, src io.Reader, expected string) error {
	old, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !old.Mode().IsRegular() {
		return fmt.Errorf("ожидался обычный исполняемый файл")
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".doctor-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	h := sha256.New()
	const limit = 256 << 20
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(src, limit+1))
	if err == nil {
		err = tmp.Chmod(old.Mode().Perm())
	}
	if err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if n == 0 || n > limit || fmt.Sprintf("sha256:%x", h.Sum(nil)) != expected {
		return fmt.Errorf("размер или SHA-256 Doctor не соответствует выпуску")
	}
	// Жёсткая ссылка сохраняет старый файл до атомарной замены.
	backup := tmp.Name() + ".previous"
	if err = os.Link(path, backup); err != nil {
		return err
	}
	defer os.Remove(backup)
	if err = os.Rename(backup, path+".previous"); err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	if err = verifyInstalled(path, expected); err != nil {
		return errors.Join(err, os.Rename(path+".previous", path))
	}
	return nil
}

func verifyInstalled(path, expected string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return err
	}
	if fmt.Sprintf("sha256:%x", h.Sum(nil)) != expected {
		return errors.New("не удалось подтвердить замену Doctor")
	}
	return nil
}
