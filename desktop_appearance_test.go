package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/app"
	pb "github.com/Hecatoncheir/doctor/internal/desktop/v1"
)

func TestDesktopAppearance(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("AppData", dir)
	config, err := os.UserConfigDir()
	if err != nil || !strings.HasPrefix(config, dir) {
		t.Fatal("не удалось изолировать настройки")
	}
	dir = filepath.Join(config, "doctor")
	for path, data := range map[string]string{
		"config.json":         `{"selected":{"storage.space":true},"network":true}`,
		"languages/test.json": `{"id":"test","name":"Тест","messages":{"desktop.prompt.connect":"Тест подключения","desktop.run":"Тест запуска"}}`,
		"themes/blue.json":    `{"id":"blue","name":"Синий","colors":{"accent":"#0000ff"}}`,
	} {
		file := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	get := func(q *pb.AppearanceRequest) *pb.AppearanceSettings {
		t.Helper()
		v, err := desktopAppearance(q)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	v := get(&pb.AppearanceRequest{})
	if v.Language != "ru" || v.Theme != "doctor" || v.Mode != "system" || v.Languages["en"] != "English" || v.Themes["blue"] != "Синий" {
		t.Fatal("неполный список")
	}
	v = get(&pb.AppearanceRequest{Language: "en", Theme: "gruvbox", Mode: "dark"})
	if v.Messages["run"] != "Run checks" || !strings.HasPrefix(v.Messages["prompt.connect"], "Connect") || v.Colors["accent"] != "#fabd2f" {
		t.Fatal("нет английского перевода или палитры")
	}
	v = get(&pb.AppearanceRequest{Language: "test", Theme: "blue"})
	if v.Messages["prompt.connect"] != "Тест подключения" || v.Messages["run"] != "Тест запуска" || v.Messages["settings"] != "Настройки" || v.Mode != "dark" || v.Colors["accent"] != "#0000ff" {
		t.Fatal("внешние ресурсы")
	}
	for _, q := range []*pb.AppearanceRequest{{Language: "missing"}, {Mode: "auto", Language: "ru"}, {Theme: "../other"}} {
		if _, err := desktopAppearance(q); err == nil {
			t.Fatal("принята неизвестная настройка")
		}
	}
	a := app.App{Config: filepath.Join(dir, "config.json")}
	if err := a.Read(); err != nil || !a.Settings.Selected["storage.space"] || !a.Settings.Network || a.Style.Language.ID != "test" || a.Style.Theme.ID != "blue" || a.Settings.DesktopMode != "dark" {
		t.Fatal("потеряны настройки", err)
	}
}
