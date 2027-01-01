package history

import (
	"fmt"
	"html"
	"maps"
	"slices"
	"strings"
)

type Change struct {
	ID     string `json:"id"`
	Before *Row   `json:"before,omitempty"`
	After  *Row   `json:"after,omitempty"`
}

func Diff(a, b []Row) []Change {
	changes := map[string]Change{}
	for _, r := range a {
		changes[r.ID] = Change{ID: r.ID, Before: &r}
	}
	for _, r := range b {
		v := changes[r.ID]
		v.ID, v.After = r.ID, &r
		changes[r.ID] = v
	}
	out := []Change{}
	for _, id := range slices.Sorted(maps.Keys(changes)) {
		c := changes[id]
		if c.Before == nil || c.After == nil || c.Before.Status != c.After.Status || !maps.Equal(c.Before.Metrics, c.After.Metrics) {
			out = append(out, c)
		}
	}
	return out
}

func (r *Row) String() string {
	if r == nil {
		return "—"
	}
	parts := []string{r.Status}
	for _, k := range slices.Sorted(maps.Keys(r.Metrics)) {
		parts = append(parts, fmt.Sprintf("%s=%g", k, r.Metrics[k]))
	}
	return strings.Join(parts, " · ")
}

func Export(rows []Row, format string) string {
	var b strings.Builder
	if format == "html" {
		b.WriteString("<!doctype html><html lang=ru><meta charset=utf-8><title>Doctor</title><h1>Doctor</h1><table><tr><th>Проверка</th><th>Результат</th></tr>\n")
		for _, r := range rows {
			fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td></tr>\n", html.EscapeString(r.ID), html.EscapeString(r.String()))
		}
		b.WriteString("</table></html>\n")
	} else {
		b.WriteString("# Doctor\n\n| Проверка | Результат |\n|---|---|\n")
		for _, r := range rows {
			fmt.Fprintf(&b, "| %s | %s |\n", html.EscapeString(r.ID), html.EscapeString(r.String()))
		}
	}
	return b.String()
}
