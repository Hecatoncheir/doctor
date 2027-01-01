package app

import (
	"context"
	"testing"
	"time"

	"github.com/Hecatoncheir/doctor/internal/catalog"
	"github.com/Hecatoncheir/doctor/internal/host"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestStartup(t *testing.T) {
	fast, periodic, heavy, network := testEntry("cpu.fast", 0), testEntry("cpu.periodic", 0), testEntry("storage.large", 0), testEntry("net.test", 0)
	periodic.Execution = &p.Execution{Cost: "periodic"}
	heavy.Execution = &p.Execution{Cost: "heavy"}
	network.Execution = &p.Execution{Network: true}
	a := App{Catalog: &catalog.Catalog{Entries: []catalog.Entry{fast, periodic, heavy, network}}, Settings: Settings{All: true}}
	if !a.Settings.Automatic(fast) || a.Settings.Automatic(periodic) || a.Settings.Automatic(heavy) {
		t.Fatal("неверный быстрый набор")
	}
	for _, tc := range []struct {
		names          []string
		fast, periodic bool
	}{
		{[]string{"all"}, true, true},
		{[]string{"manual"}, false, false},
		{[]string{"custom", periodic.ID}, false, true},
	} {
		s, err := a.WithStartup(tc.names)
		if err != nil || s.Automatic(fast) != tc.fast || s.Automatic(periodic) != tc.periodic || s.Automatic(heavy) || !s.Enabled(fast) {
			t.Fatal(tc, s, err)
		}
	}
	for _, names := range [][]string{nil, {"invalid"}, {"quick", fast.ID}, {"custom", heavy.ID}, {"custom", network.ID}, {"custom", fast.ID, fast.ID}} {
		if _, err := a.WithStartup(names); err == nil {
			t.Fatal(names)
		}
	}
	a.Manager.Available = func(string) bool { return true }
	a.Settings.Startup = "manual"
	requests := make(chan string)
	close(requests)
	r := a.Dashboard(t.Context(), requests, nil)
	if len(r.Results) != 4 || r.Results[0].Status != Manual || r.Results[1].Status != Manual || r.Results[2].Status != Manual || r.Results[3].Status != "SKIP" {
		t.Fatal(r)
	}
}

func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(3 * time.Second):
		t.Fatal("не дождались события")
	}
	panic("unreachable")
}

func TestParallelProgress(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var b batch
	started := make(chan int, parallelism+1)
	release := make(chan struct{})
	for i := range parallelism + 1 {
		b.report.Results = append(b.report.Results, Item{Result: p.Result{Status: Waiting}})
		b.tasks = append(b.tasks, task{index: i, run: func(*host.Sample) p.Result {
			started <- i
			select {
			case <-ctx.Done():
			case <-release:
			}
			return p.Result{Status: "PASS"}
		}})
	}
	reports := make(chan Report, parallelism+2)
	done := make(chan bool, 1)
	go func() {
		b.execute(ctx, host.System{}, runOptions{notify: func(r Report) { reports <- r }})
		done <- true
	}()
	first := receive(t, reports)
	for i, row := range first.Results {
		if row.Running != (i < parallelism) {
			t.Fatalf("задача %d, состояние %s", i, row.DisplayStatus())
		}
	}
	for range parallelism {
		if receive(t, started) >= parallelism {
			t.Fatal("лишняя задача")
		}
	}
	release <- struct{}{}
	progress := receive(t, reports)
	if progress.Results[parallelism].DisplayStatus() != "RUN" {
		t.Fatal("очередь не продвинулась")
	}
	if receive(t, started) != parallelism {
		t.Fatal("очередь")
	}
	close(release)
	receive(t, done)
	n := 0
	for i, it := range progress.Results {
		if it.Status == "PASS" {
			n++
		}
		if first.Results[i].Status != Waiting || b.report.Results[i].Status != "PASS" {
			t.Fatal("изменился предыдущий снимок")
		}
	}
	if n != 1 {
		t.Fatal(progress)
	}
}

func TestManualRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	requests := make(chan string)
	reports := make(chan Report, 8)
	started := make(chan *host.Sample, 3)
	release := make(chan struct{}, 1)
	job := task{index: 1, run: func(s *host.Sample) p.Result {
		started <- s
		select {
		case <-ctx.Done():
		case <-release:
		}
		return p.Result{Status: "INFO"}
	}}
	b := batch{report: Report{Results: []Item{{ID: "cpu", Result: p.Result{Status: Manual}}, {ID: "cpu.test", Result: p.Result{Status: Manual}}}}, byID: map[string]task{"cpu.test": job}}
	done := make(chan bool, 1)
	go func() {
		b.execute(ctx, host.System{}, runOptions{requests: requests, notify: func(r Report) { reports <- r }})
		done <- true
	}()
	if receive(t, reports).Results[1].Status != Manual {
		t.Fatal("самопроизвольный запуск")
	}
	requests <- "cpu.test"
	if receive(t, reports).Results[1].Status != Waiting {
		t.Fatal("нет промежуточного состояния")
	}
	old := receive(t, started)
	requests <- "cpu.test"
	requests <- "unknown"
	release <- struct{}{}
	r := receive(t, reports)
	if r.Results[0].Status != Manual || r.Results[1].Status != "INFO" {
		t.Fatal(r)
	}
	requests <- "cpu.test"
	if receive(t, started) == old {
		t.Fatal("повторный запуск использует старые данные")
	}
	cancel()
	receive(t, done)
}

func TestMonitorRefreshOne(t *testing.T) {
	a := App{Catalog: &catalog.Catalog{Entries: []catalog.Entry{testEntry("cpu.fast", 2), testEntry("cpu.slow", 10)}}, Settings: Settings{All: true}}
	a.Manager.Available = func(string) bool { return false }
	start := time.Now()
	initial := a.Run(t.Context(), "")
	for i := range initial.Results {
		initial.Results[i].Status = "PASS"
	}
	s := a.Schedule(initial, start)
	r, ok := s.RefreshOne(t.Context(), start.Add(time.Minute), "cpu.slow")
	if !ok || r.Results[0].Status != "PASS" || r.Results[1].Status != "SKIP" || !s.next["cpu.fast"].Equal(start.Add(2*time.Second)) {
		t.Fatal(r, s.next)
	}
}

func TestRecommendationsByCheck(t *testing.T) {
	a := App{Catalog: &catalog.Catalog{}, Settings: Settings{All: true}}
	first, second, blocked := testEntry("first", 0), testEntry("second", 0), testEntry("blocked", 0)
	common := p.Tool{Binary: "common"}
	first.Tools = append(first.Tools, common)
	second.Tools = append(second.Tools, common)
	blocked.Execution = &p.Execution{Network: true}
	a.Entries = []catalog.Entry{first, second, blocked}
	a.Manager.Available = func(bin string) bool { return bin == "first" }
	r := a.Run(t.Context(), "")
	if len(r.Recommendations) != 2 || r.Recommendations[0].Binary != "common" || r.Recommendations[1].Binary != "second" {
		t.Fatal(r.Recommendations)
	}
	if len(r.Results[0].Recommendations) != 1 || r.Results[0].Recommendations[0].Binary != "common" {
		t.Fatal(r.Results[0])
	}
	deps := r.Results[1].Recommendations
	if len(deps) != 2 || deps[0].Binary != "second" || deps[1].Binary != "common" || len(r.Results[2].Recommendations) != 0 {
		t.Fatal(r.Results)
	}
}

func TestRecheckInstalledTool(t *testing.T) {
	a := &App{}
	available := map[string]bool{"sensors": true}
	a.Manager.Available = func(bin string) bool { return available[bin] }
	missing := []p.Tool{{Binary: "sensors"}}
	initial := Report{Results: []Item{
		{ID: "cpu.load", Result: p.Result{Status: "PASS", Message: "старое значение"}},
		{ID: "hardware.sensors", Recommendations: missing, Result: skipped("sensors")},
		{ID: "other.shared", Recommendations: missing, Result: skipped("sensors")},
		{ID: "other.more", Recommendations: []p.Tool{{Binary: "sensors"}, {Binary: "nvme"}}, Result: skipped("sensors nvme")},
	}}
	b := batch{app: a, report: initial, byID: map[string]task{"hardware.sensors": {index: 1, run: func(*host.Sample) p.Result { return p.Result{Status: "INFO", Message: "42 °C"} }}}}
	requests := make(chan string, 1)
	requests <- "hardware.sensors"
	close(requests)
	b.execute(t.Context(), a.System, runOptions{requests: requests})
	rows := b.report.Results
	if rows[0].Message != "старое значение" || rows[1].Message != "42 °C" || len(rows[1].Recommendations) != 0 || rows[2].Status != Manual {
		t.Fatal(rows)
	}
	if len(b.report.Recommendations) != 1 || b.report.Recommendations[0].Binary != "nvme" || len(rows[3].Recommendations) != 1 || rows[3].Status != "SKIP" {
		t.Fatal(b.report)
	}
}

func TestPartialInstallDoesNotRunCheck(t *testing.T) {
	a := &App{Settings: Settings{All: true, Startup: "manual"}, Catalog: &catalog.Catalog{}}
	e := testEntry("cpu.extra", 0)
	e.Tools = []p.Tool{{Binary: "first"}, {Binary: "second"}}
	a.Entries = []catalog.Entry{e}
	firstInstalled := false
	a.Manager.Available = func(bin string) bool { return bin == "first" && firstInstalled }
	requests := make(chan string, 1)
	requests <- e.ID
	close(requests)
	r := a.Dashboard(t.Context(), requests, func(Report) { firstInstalled = true })
	if len(r.Results) != 1 || r.Results[0].Status != "SKIP" || len(r.Recommendations) != 1 || r.Recommendations[0].Binary != "second" {
		t.Fatal(r)
	}
}

func TestRunForTool(t *testing.T) {
	a := App{Catalog: &catalog.Catalog{Entries: []catalog.Entry{testEntry("cpu.one", 0), testEntry("cpu.two", 0)}}}
	a.Manager.Available = func(bin string) bool { return false }
	if tools := a.MissingTools(); len(tools) != 2 {
		t.Fatal(tools)
	}
	a.Manager.Available = func(bin string) bool {
		if bin != "cpu.two" {
			t.Fatalf("затронута другая проверка %q", bin)
		}
		return false
	}
	r := a.RunForTool(t.Context(), "cpu.two")
	if len(r.Results) != 1 || r.Results[0].ID != "cpu.two" {
		t.Fatal(r)
	}
}

func TestSelectionDoesNotExpandPrefixes(t *testing.T) {
	cpu, child, other, disabled := testEntry("cpu.load", 0), testEntry("cpu.load.extra", 0), testEntry("addon.one", 0), testEntry("cpu.off", 0)
	cpu.Category = "cpu"
	child.Category = "storage"
	other.Category = "cpu"
	disabled.Category = "cpu"
	a := App{Catalog: &catalog.Catalog{Entries: []catalog.Entry{cpu, child, other, disabled}}, Settings: Settings{All: true, Selected: map[string]bool{disabled.ID: false}}}
	a.Manager.Available = func(string) bool { return false }
	single := a.RunSelection(t.Context(), cpu.ID, false, nil)
	if len(single.Results) != 1 || single.Results[0].ID != cpu.ID {
		t.Fatal(single)
	}
	category := a.RunSelection(t.Context(), cpu.ID, true, nil)
	if len(category.Results) != 2 || category.Results[0].ID != cpu.ID || category.Results[1].ID != other.ID {
		t.Fatal(category)
	}
	if r := a.RunSelection(t.Context(), "missing", true, nil); len(r.Results) != 0 || len(r.Errors) == 0 {
		t.Fatal(r)
	}
}

func TestGroupSkipsHeavyAndOtherCategories(t *testing.T) {
	b := batch{report: Report{Results: []Item{
		{ID: "a", Group: "CPU", Result: p.Result{Status: Manual}},
		{ID: "b", Group: "CPU", Result: p.Result{Status: Manual}},
		{ID: "c", Group: "GPU", Result: p.Result{Status: Manual}},
	}}, byID: map[string]task{"a": {index: 0}, "b": {index: 1, heavy: true}, "c": {index: 2}}}
	if !b.request("group:a") || len(b.tasks) != 1 || b.tasks[0].index != 0 || b.request("group:a") {
		t.Fatal(b.tasks)
	}
	if !b.request("b") {
		t.Fatal("не удалось запустить тяжёлую проверку отдельно")
	}
}
