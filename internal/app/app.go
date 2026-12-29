package app

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/catalog"
	"github.com/Hecatoncheir/doctor/internal/host"
	"github.com/Hecatoncheir/doctor/internal/packages"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

type Settings struct {
	All      bool            `json:"all"`
	Selected map[string]bool `json:"selected,omitempty"`
}

func (s Settings) Enabled(e catalog.Entry) bool {
	if value, ok := s.Selected[e.ID]; ok {
		return value
	}
	return s.All || e.Recommended || !e.Builtin
}

type App struct {
	*catalog.Catalog
	System            host.System
	Manager           packages.Manager
	Settings          Settings
	Config, Directory string
	First             bool
}

func (a *App) Read() error {
	b, err := os.ReadFile(a.Config)
	if os.IsNotExist(err) {
		a.First = true
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, &a.Settings)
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
	a.First = false
	return nil
}

type Item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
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

func (a *App) Run(ctx context.Context, filter string) Report {
	r := Report{Results: []Item{}, Recommendations: []p.Tool{}, Errors: append([]string{}, a.Errors...)}
	seen := map[string]bool{}
	for _, e := range a.Entries {
		if !a.System.Applies(e.Manifest) {
			continue
		}
		if filter == "" && !a.Settings.Enabled(e) {
			continue
		}
		if filter != "" && filter != "all" && e.ID != filter && !strings.HasPrefix(e.ID, filter+".") {
			continue
		}
		var missing []string
		for _, tool := range e.Tools {
			if a.Manager.Available(tool.Binary) {
				continue
			}
			missing = append(missing, tool.Binary)
			key := tool.Binary + "@" + tool.Packages[a.System.Distro]
			if !seen[key] {
				r.Recommendations = append(r.Recommendations, tool)
				seen[key] = true
			}
		}
		result := p.Result{Status: "SKIP", Message: "Требуется " + strings.Join(missing, ", ")}
		if len(missing) == 0 {
			result = a.runOne(ctx, e)
		}
		r.Results = append(r.Results, Item{e.ID, e.Name, result})
	}
	if len(r.Results) == 0 {
		r.Errors = append(r.Errors, "Нет подходящих проверок. Используйте doctor list, настройки или doctor install <URL>")
	}
	return r
}

func (a *App) runOne(ctx context.Context, e catalog.Entry) p.Result {
	input, err := a.System.Input(ctx, e.Manifest)
	if err != nil {
		return p.Result{Status: "UNKNOWN", Message: err.Error()}
	}
	return a.Engine.Check(ctx, e.Module, input)
}
