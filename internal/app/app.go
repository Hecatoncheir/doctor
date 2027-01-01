package app

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"

	"github.com/Hecatoncheir/doctor/internal/catalog"
	"github.com/Hecatoncheir/doctor/internal/history"
	"github.com/Hecatoncheir/doctor/internal/host"
	"github.com/Hecatoncheir/doctor/internal/packages"
	"github.com/Hecatoncheir/doctor/internal/presentation"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

type Settings struct {
	History  history.Policy  `json:"history,omitzero"`
	Startup  string          `json:"startup,omitempty"`
	Auto     []string        `json:"auto,omitempty"`
	Profiles []string        `json:"profiles,omitempty"`
	Network  bool            `json:"network,omitempty"`
	All      bool            `json:"all"`
	Selected map[string]bool `json:"selected,omitempty"`
	Theme    string          `json:"theme,omitempty"`
	Language string          `json:"language,omitempty"`
}

func (s Settings) Enabled(e catalog.Entry) bool {
	if value, ok := s.Selected[e.ID]; ok {
		return value
	}
	if len(s.Profiles) > 0 {
		return slices.ContainsFunc(s.Profiles, func(id string) bool { return member(e.Manifest, id) })
	}
	return s.All || e.Recommended || !e.Builtin
}

type App struct {
	*catalog.Catalog
	System            host.System
	Manager           packages.Manager
	Settings          Settings
	Resources         presentation.Bundle
	Style             presentation.Style
	Config, Directory string
	First             bool
}

func (a *App) Read() error {
	b, err := os.ReadFile(a.Config)
	if os.IsNotExist(err) {
		a.First = true
		a.ReloadStyle()
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, &a.Settings); err != nil {
		return err
	}
	a.ReloadStyle()
	return nil
}

func (a *App) ReloadStyle() {
	a.Resources = presentation.Load(filepath.Dir(a.Config))
	a.Style = a.Resources.Resolve(a.Settings.Theme, a.Settings.Language)
	for _, v := range []struct{ requested, effective string }{
		{a.Settings.Theme, a.Style.Theme.ID}, {a.Settings.Language, a.Style.Language.ID},
	} {
		if v.requested != "" && v.requested != v.effective {
			a.Resources.Warnings = append(a.Resources.Warnings, a.Style.Text("missing.resource")+" · "+v.requested+" → "+v.effective)
		}
	}
}

func (a *App) Name(e catalog.Entry) string {
	if v := a.Style.Module(e.ID, e.Translations)["name"]; v != "" {
		return v
	}
	return e.Name
}

func (a *App) Save(s Settings) error {
	dir := filepath.Dir(a.Config)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "config-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(s)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Rename(f.Name(), a.Config); err != nil {
		return err
	}
	a.Settings = s
	a.Style = a.Resources.Resolve(s.Theme, s.Language)
	a.First = false
	return nil
}

type Item struct {
	Recommendations []p.Tool `json:"-"`
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	p.Result
}

type Report struct {
	Results         []Item   `json:"results"`
	Recommendations []p.Tool `json:"recommendations"`
	Errors          []string `json:"errors"`
}

func (r Report) Code() int {
	if len(r.Errors) > 0 || len(r.Results) == 0 {
		return 2
	}
	code := 0
	for _, it := range r.Results {
		switch it.Status {
		case "ERROR":
			return 2
		case "CRITICAL", "FAIL":
			code = 1
		}
	}
	return code
}

func (a *App) runOne(ctx context.Context, sample *host.Sample, e catalog.Entry, words map[string]string) p.Result {
	input, err := sample.Input(ctx, e.Manifest)
	if err != nil {
		return p.Result{Status: "UNKNOWN", Message: err.Error()}
	}
	if len(e.Translations) > 0 {
		input.Language = a.Style.WithDefaults().Language.ID
		input.Messages = words
	}
	return a.Engine.Check(ctx, e.Module, input)
}

// Код вычисляется из фактического результата, в том числе после повторного запуска.
func (it Item) MarshalJSON() ([]byte, error) {
	type plain Item
	return json.Marshal(struct {
		plain
		Code string `json:"code,omitempty"`
	}{plain(it), it.Code()})
}
