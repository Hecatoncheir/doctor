package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

func atomicConfig(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "config-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	if err = os.Rename(f.Name(), path); err != nil {
		return err
	}
	return verifyConfig(path, data)
}

func verifyConfig(path string, want []byte) error {
	got, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(got, want) {
		return errors.New("настройки изменились, повторите просмотр")
	}
	return nil
}

func (a *App) Backup() (Settings, error) {
	var s Settings
	data, err := os.ReadFile(a.Config + ".previous")
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(data, &s)
	return s, err
}

func (a *App) Save(s Settings) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	old, err := os.ReadFile(a.Config)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if !bytes.Equal(old, a.configData) {
		return errors.New("настройки изменились, повторите просмотр")
	}
	data = append(data, '\n')
	if len(old) > 0 && !bytes.Equal(old, data) {
		if err = atomicConfig(a.Config+".previous", old); err != nil {
			return err
		}
	}
	if err = atomicConfig(a.Config, data); err != nil {
		return err
	}
	a.configData = data
	a.Settings = s
	a.Style = a.Resources.Resolve(s.Theme, s.Language)
	a.First = false
	return nil
}
