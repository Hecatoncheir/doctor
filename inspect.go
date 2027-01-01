package main

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/catalog"
	"github.com/Hecatoncheir/doctor/internal/host"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func inspectable(a *app.App) []string {
	var ids []string
	if a.System.OS != "linux" || a.Catalog == nil {
		return nil
	}
	for _, e := range a.Entries {
		allowed := e.Builtin && e.ID == "memory.modules" || e.Execution != nil && e.Execution.Privileged && !e.Execution.Network
		if allowed && a.System.Applies(e.Manifest) && slices.Equal(e.Requires, []string{"memory.modules"}) && len(e.Tools) == 0 {
			ids = append(ids, e.ID)
		}
	}
	return ids
}

func inspectPlan(a *app.App, r request) (plan, error) {
	if len(r.Names) != 0 || !slices.Contains(inspectable(a), r.Target) {
		return plan{}, fmt.Errorf("нет разрешённого источника для %q", r.Target)
	}
	source := host.PlanDIMMs()
	commands := source.Commands()
	if len(commands) == 0 {
		return plan{}, fmt.Errorf("SMBIOS Type 17 недоступен")
	}
	details := []string{a.Style.Text("inspect.dimm")}
	details = append(details, commands...)
	index := slices.IndexFunc(a.Entries, func(e catalog.Entry) bool { return e.ID == r.Target })
	e := a.Entries[index]
	details = append(details, e.Source)
	result := new(p.Result)
	return plan{Title: a.Style.Text("maintenance.inspect") + " · " + r.Target, Details: details, Result: result, Apply: func(ctx context.Context) error {
		// Сервер MCP закрывает среду WASM после составления плана.
		fresh, err := openApp(ctx)
		if err != nil {
			return err
		}
		defer fresh.Engine.Close(ctx)
		if !slices.Contains(inspectable(fresh), r.Target) {
			return fmt.Errorf("модуль недоступен")
		}
		if e.Builtin {
			i := slices.IndexFunc(fresh.Entries, func(v catalog.Entry) bool { return v.ID == e.ID && v.Builtin })
			if i < 0 {
				return fmt.Errorf("официальная проверка недоступна")
			}
			e = fresh.Entries[i]
		}
		dimms, err := source.Read(ctx)
		if err != nil {
			return err
		}
		*result = inspectMemory(ctx, fresh, e, dimms)
		return nil
	}}, nil
}

func inspectMemory(ctx context.Context, a *app.App, e catalog.Entry, dimms []p.DIMM) p.Result {
	data, _ := json.Marshal(dimms)
	in := p.Input{OS: a.System.OS, Arch: a.System.Arch, Distro: a.System.Distro, Language: a.Style.WithDefaults().Language.ID,
		Messages: a.Style.Module(e.ID, e.Translations), Facts: map[string]json.RawMessage{"memory.modules": data}}
	return a.Engine.Check(ctx, e.Module, in)
}
