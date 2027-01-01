// Package workstation собирает факты для отдельных наборов doctor-checks.
package workstation

import (
	"context"

	"github.com/Hecatoncheir/doctor/internal/reclaim"
)

type Data struct {
	Present map[string]bool  `json:"present"`
	Values  map[string]int64 `json:"values"`
	Missing []string         `json:"missing,omitempty"`
}

func newData() Data { return Data{Present: map[string]bool{}, Values: map[string]int64{}} }
func Known(key string) bool {
	switch key {
	case "dev.toolchains", "dev.mobile", "dev.containers", "dev.caches", "gaming.steam", "gaming.runtime", "gaming.shaders", "ai.compute", "ai.ollama", "ai.models", "ai.duplicates":
		return true
	}
	return false
}
func Heavy(key string) bool {
	switch key {
	case "dev.caches", "gaming.shaders", "ai.models", "ai.duplicates":
		return true
	}
	return false
}

type Cleanup struct {
	Files   reclaim.Files
	Details []string
	Apply   func(context.Context) error
}
