package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/app"
	pb "github.com/Hecatoncheir/doctor/internal/desktop/v1"
)

func desktopAppearance(q *pb.AppearanceRequest) (*pb.AppearanceSettings, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	a := &app.App{Config: filepath.Join(dir, "doctor", "config.json")}
	if err = a.Read(); err != nil {
		return nil, err
	}
	if q.Language != "" || q.Theme != "" || q.Mode != "" {
		if err := saveAppearance(a, q); err != nil {
			return nil, err
		}
		a.ReloadStyle()
	}
	return appearanceSettings(a), nil
}

func saveAppearance(a *app.App, q *pb.AppearanceRequest) error {
	next := a.Settings
	if q.Language != "" {
		if a.Resources.Languages[q.Language].ID == "" {
			return fmt.Errorf("неизвестный язык")
		}
		next.Language = q.Language
	}
	if q.Theme != "" {
		if a.Resources.Themes[q.Theme].ID == "" {
			return fmt.Errorf("неизвестная тема")
		}
		next.Theme = q.Theme
	}
	switch q.Mode {
	case "":
	case "system":
		next.DesktopMode = ""
	case "light", "dark":
		next.DesktopMode = q.Mode
	default:
		return fmt.Errorf("неизвестный режим окна")
	}
	return a.Save(next)
}

func appearanceSettings(a *app.App) *pb.AppearanceSettings {
	out := &pb.AppearanceSettings{Language: a.Style.Language.ID, Theme: a.Style.Theme.ID, Mode: a.Settings.DesktopMode, Languages: map[string]string{}, Themes: map[string]string{}, Colors: a.Style.Colors, Messages: map[string]string{}, Warnings: a.Resources.Warnings}
	if out.Mode != "light" && out.Mode != "dark" {
		out.Mode = "system"
	}
	for id, l := range a.Resources.Languages {
		out.Languages[id] = l.Name
	}
	for id, t := range a.Resources.Themes {
		out.Themes[id] = t.Name
	}
	for key := range a.Resources.Languages["ru"].Messages {
		if name, ok := strings.CutPrefix(key, "desktop."); ok {
			out.Messages[name] = a.Style.Text(key)
		}
	}
	return out
}
