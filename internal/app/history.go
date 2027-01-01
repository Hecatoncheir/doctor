package app

import (
	"context"
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"regexp"
	"time"

	"github.com/Hecatoncheir/doctor/internal/history"
)

func (a *App) History() history.Store {
	return history.Store{File: filepath.Join(filepath.Dir(a.Config), "history.sqlite"), Policy: a.Settings.History.Defaults()}
}

var metricName = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,80}$`)

func anonymous(s string) string { return fmt.Sprintf("external-%x", sha256.Sum256([]byte(s)))[:25] }

// Сохраняем числовые показатели без произвольного текста и подписей.
// Идентификаторы сторонних модулей и их показателей заменяем псевдонимами.
func (a *App) HistoryRows(items []Item) []history.Row {
	official := map[string]bool{}
	for _, e := range a.Entries {
		official[e.ID] = e.Builtin
	}
	var rows []history.Row
	for _, item := range items {
		if item.Code() == "" {
			continue
		}
		row := history.Row{ID: item.ID, Status: item.Status, Metrics: map[string]float64{}}
		if !official[item.ID] {
			row.ID = anonymous(item.ID)
		}
		for _, m := range item.Metrics {
			k := m.Key
			if !official[item.ID] || !metricName.MatchString(k) {
				k = anonymous(k)
			}
			row.Metrics[k] = m.Value
		}
		rows = append(rows, row)
	}
	return rows
}

func (b *batch) record(ctx context.Context, kind string, items []Item) {
	if !b.app.Settings.History.Enabled || ctx.Err() != nil {
		return
	}
	rows := b.app.HistoryRows(items)
	if len(rows) == 0 {
		return
	}
	if err := b.app.History().Save(ctx, time.Now(), kind, rows); err != nil {
		b.report.Errors = append(b.report.Errors, "SQLite · "+err.Error())
	}
}
