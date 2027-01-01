package reclaim

import (
	"testing"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestProjection(t *testing.T) {
	root := p.Mount{Device: "8:1", Path: "/", Space: p.Capacity{Total: 1001, Available: 30}}
	home := p.Mount{Device: "8:2", Path: "/home", Space: p.Capacity{Total: 1000, Available: 90}}
	files := Files{{"8:1", 1}: {"pacman", 60}, {"8:2", 1}: {"yay", 6}}
	files.Merge(Files{{"8:2", 1}: {"pacman", 6}, {"8:2", 2}: {"go", 4}})
	rows, missing := files.Project([]p.Mount{root, home, home})
	if missing || len(rows) != 2 || rows[0].After != 90 || rows[0].Remaining != 11 || rows[1].AfterPct != 10 || rows[1].Remaining != 0 || rows[1].Sources["go"] != 4 {
		t.Fatal(rows)
	}
	home.ReadOnly = true
	rows, missing = files.Project([]p.Mount{root, home})
	if !missing || len(rows) != 1 {
		t.Fatal(rows)
	}
	both := Files{{"8:1", 1}: {"pacman", 60}, {"8:1", 2}: {"yay", 12}}
	rows, missing = both.Project([]p.Mount{root})
	if missing || len(rows) != 1 || rows[0].After != 102 || rows[0].Before != 30 || rows[0].Remaining != 0 {
		t.Fatal(rows)
	}
}

func TestSuggestions(t *testing.T) {
	m := p.Mount{Device: "8:1", Path: "/", Space: p.Capacity{Total: 100, Available: 4}}
	home := p.Mount{Device: "8:2", Path: "/home", Space: m.Space}
	files := Files{{"8:1", 1}: {"pacman", 2}}
	rows, missing := files.project([]p.Mount{m, home, home}, "8:2", true)
	if missing || len(rows) != 2 || len(rows[0].Next) != 1 || len(rows[1].Next) != 3 || rows[1].Gain != 0 || rows[0].Remaining != 4 {
		t.Fatal(rows)
	}
	rows, _ = files.project([]p.Mount{m}, "8:1", true)
	if len(rows[0].Next) != 3 {
		t.Fatal(rows)
	}
	m.Space.Available = 8
	rows, _ = files.project([]p.Mount{m}, "8:1", true)
	if len(rows[0].Next) != 0 {
		t.Fatal(rows)
	}
	m.Space.Total = 0
	rows, _ = files.project([]p.Mount{m}, "8:1", true)
	if len(rows) != 0 {
		t.Fatal(rows)
	}
}
