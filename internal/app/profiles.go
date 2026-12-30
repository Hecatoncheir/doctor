package app

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/catalog"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

type Profile struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Checks []string `json:"checks"`
}

func member(m p.Manifest, id string) bool {
	return id == "recommended" && m.Recommended || slices.Contains(m.Profiles, id)
}

func (a *App) Profiles() []Profile {
	ids := []string{"recommended", "hardware", "arch", "performance", "storage", "network", "security", "development", "gaming", "ai", "deep"}
	for _, e := range a.Entries {
		for _, id := range e.Profiles {
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	profiles := make([]Profile, 0, len(ids))
	for _, id := range ids {
		key := "profile." + id
		name := a.Style.Text(key)
		if name == key {
			name = id
		}
		v := Profile{ID: id, Name: name, Checks: []string{}}
		for _, e := range a.Entries {
			if a.System.Applies(e.Manifest) && member(e.Manifest, id) {
				v.Checks = append(v.Checks, e.ID)
			}
		}
		profiles = append(profiles, v)
	}
	return profiles
}

func (a *App) WithProfiles(ids []string) (Settings, error) {
	s := a.Settings
	s.Selected = nil
	s.All = false
	s.Profiles = nil
	available := a.Profiles()
	for _, id := range ids {
		if !slices.ContainsFunc(available, func(v Profile) bool { return v.ID == id }) || slices.Contains(s.Profiles, id) {
			return s, fmt.Errorf("неизвестный или повторный профиль %q", id)
		}
		s.Profiles = append(s.Profiles, id)
	}
	if len(ids) == 0 {
		return s, fmt.Errorf("выберите хотя бы один профиль")
	}
	return s, nil
}

func (s Settings) matches(e catalog.Entry, filter string) bool {
	if e.ID == "system.memory" && (filter == "memory" || filter == "memory.usage") {
		return true
	}
	if filter == "" {
		return s.Enabled(e)
	}
	if id, ok := strings.CutPrefix(filter, "@"); ok {
		return member(e.Manifest, id)
	}
	return filter == "all" || filter == e.Category || filter == e.ID || strings.HasPrefix(e.ID, filter+".")
}

func (a *App) blocked(e catalog.Entry, filter string) string {
	policy := e.Execution
	if policy == nil {
		return ""
	}
	switch {
	case policy.Privileged:
		return a.Style.Text("policy.privileged")
	case policy.Network && !a.Settings.Network:
		return a.Style.Text("policy.network")
	case policy.Cost == "heavy" && filter != e.ID:
		return a.Style.Text("policy.heavy") + " doctor check " + e.ID
	}
	return ""
}
