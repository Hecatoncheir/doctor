package app

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/catalog"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestHistoryPrivacy(t *testing.T) {
	a := App{Catalog: &catalog.Catalog{Entries: []catalog.Entry{testEntry("cpu.load", 0)}}}
	r := p.Result{Status: "PASS", Message: "private machine", Details: []string{"private path"}, Metrics: []p.Metric{{Key: "load", Label: "private label", Value: 12}, {Key: "/home/private", Value: 11}}}
	rows := a.HistoryRows([]Item{{ID: "cpu.load", Result: r}, {ID: "private.module", Result: r}, {ID: "hidden", Result: p.Result{Status: Waiting}}})
	data, err := json.Marshal(rows)
	if err != nil || len(rows) != 2 || rows[0].Metrics["load"] != 12 || strings.Contains(string(data), "private") {
		t.Fatal(string(data), err)
	}
}
