package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Hecatoncheir/doctor/internal/app"
	"github.com/Hecatoncheir/doctor/internal/selfupdate"
)

var officialDigest string

func officialBundle(a *app.App) selfupdate.Bundle {
	return selfupdate.Bundle{Tag: version, Hash: officialDigest, Path: filepath.Join(filepath.Dir(a.Config), "official.bundle")}
}

func loadOfficial(ctx context.Context, a *app.App) {
	if variant != "doctor-minimal" || officialDigest == "" {
		return
	}
	b := officialBundle(a)
	data, err := b.Read()
	if os.IsNotExist(err) {
		return
	}
	if err == nil {
		err = a.Catalog.AddBundle(ctx, data, b.Path)
	}
	if err != nil {
		a.Errors = append(a.Errors, err.Error()+" · doctor-minimal install official")
	}
}

func officialPlan(a *app.App, names []string) (plan, error) {
	if variant != "doctor-minimal" || len(officialDigest) != 64 {
		return plan{}, fmt.Errorf("нужна минимальная сборка из выпуска")
	}
	if len(names) > 1 {
		return plan{}, fmt.Errorf("укажите один профиль, recommended или all")
	}
	b := officialBundle(a)
	details := []string{b.URL(), b.Path, "SHA-256 · " + b.Hash}
	var selection plan
	if len(names) == 1 {
		r := request{Action: "settings", Target: names[0]}
		if names[0] != "all" && names[0] != "recommended" {
			r.Target = "profiles"
			r.Names = names
		}
		var err error
		selection, err = settingsPlan(a, r)
		if err != nil {
			return plan{}, err
		}
		details = append(details, selection.Title+" · "+names[0])
	}
	return plan{Title: a.Style.Text("official.download"), Details: details, Apply: func(ctx context.Context) error {
		if err := b.Install(ctx); err != nil {
			return err
		}
		if selection.Apply != nil {
			return selection.Apply(ctx)
		}
		return nil
	}}, nil
}
