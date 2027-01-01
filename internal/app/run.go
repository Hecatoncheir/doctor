package app

import (
	"context"
	"slices"
	"strings"
	"sync"

	"github.com/Hecatoncheir/doctor/internal/catalog"
	"github.com/Hecatoncheir/doctor/internal/history"
	"github.com/Hecatoncheir/doctor/internal/host"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// Промежуточные состояния принадлежат интерфейсу. WASM их возвращать не может.
const (
	Waiting     = "WAIT"
	Manual      = "MANUAL"
	parallelism = 4
)

type runOptions struct {
	monitor         bool
	exact, category string
	dependency      string
	target          string
	cached          map[string]p.Result
	history         *host.RSSHistory
	thermal         *host.ThermalHistory
	notify          func(Report)
	requests        <-chan string
}

type task struct {
	builtin bool
	index   int
	heavy   bool
	fresh   bool
	run     func(*host.Sample) p.Result
}

type batch struct {
	app    *App
	report Report
	tasks  []task
	byID   map[string]task
}

func (a *App) Run(ctx context.Context, filter string) Report {
	return a.run(ctx, filter, runOptions{})
}

// RunWithProgress сохраняет семантику разовой проверки и сообщает о готовых строках.
func (a *App) RunWithProgress(ctx context.Context, filter string, notify func(Report)) Report {
	return a.run(ctx, filter, runOptions{notify: notify})
}

// RunSelection запускает точный ID или включённые проверки его категории.
// Для всей группы действуют ограничения массового запуска.
func (a *App) RunSelection(ctx context.Context, id string, group bool, notify func(Report)) Report {
	if id != "" && !group {
		return a.run(ctx, id, runOptions{exact: id, notify: notify})
	}
	for _, e := range a.Entries {
		if e.ID == id && a.System.Applies(e.Manifest) {
			return a.run(ctx, "", runOptions{category: categoryOf(e), notify: notify})
		}
	}
	return Report{Errors: []string{a.Style.Text("none")}}
}

// RunForTool ограничивает разовый отчёт модулями с указанной зависимостью.
func (a *App) RunForTool(ctx context.Context, binary string) Report {
	if binary == "" {
		return Report{}
	}
	return a.run(ctx, "all", runOptions{dependency: binary})
}

// MissingTools читает декларации зависимостей без запуска диагностики.
func (a *App) MissingTools() []p.Tool {
	var tools []p.Tool
	for _, e := range a.Entries {
		if len(e.Tools) > 0 && a.System.Applies(e.Manifest) && a.blocked(e, "all") == "" {
			tools = append(tools, a.missingTools(e, a.Style.Module(e.ID, e.Translations))...)
		}
	}
	return tools
}

func (a *App) Stream(ctx context.Context, notify func(Report)) Report {
	return a.run(ctx, "", runOptions{notify: notify, monitor: true})
}

// Dashboard принимает точные ID до закрытия экрана.
func (a *App) Dashboard(ctx context.Context, requests <-chan string, notify func(Report)) Report {
	return a.run(ctx, "", runOptions{notify: notify, requests: requests})
}

func (a *App) run(ctx context.Context, filter string, opt runOptions) Report {
	b := batch{
		app:    a,
		report: Report{Results: []Item{}, Recommendations: []p.Tool{}, Errors: append([]string{}, a.Errors...)},
		byID:   map[string]task{},
	}
	for _, e := range a.Entries {
		if ctx.Err() != nil {
			break
		}
		if opt.exact != "" && e.ID != opt.exact || opt.category != "" && categoryOf(e) != opt.category {
			continue
		}
		if opt.dependency != "" && !slices.ContainsFunc(e.Tools, func(tool p.Tool) bool { return tool.Binary == opt.dependency }) {
			continue
		}
		if a.System.Applies(e.Manifest) && a.Settings.matches(e, filter) {
			item := Item{ID: e.ID, Name: a.Name(e), Group: a.CheckGroup(e)}
			item.Result, item.Recommendations = b.plan(ctx, a, e, filter, opt)
			b.report.Results = append(b.report.Results, item)
		}
	}
	if len(b.report.Results) == 0 && opt.dependency == "" {
		b.report.Errors = append(b.report.Errors, a.Style.Text("none"))
	}
	b.report.collectTools(a.System.Distro)
	b.execute(ctx, a.System, opt)
	if a.Settings.History.Enabled && opt.requests == nil {
		if opt.monitor {
			var fresh []Item
			for _, item := range b.report.Results {
				if _, cached := opt.cached[item.ID]; !cached {
					fresh = append(fresh, item)
				}
			}
			b.record(ctx, history.Sample, fresh)
		} else {
			b.record(ctx, history.Report, b.report.Results)
		}
	}
	if err := ctx.Err(); err != nil && opt.requests == nil {
		b.report.Errors = append(b.report.Errors, err.Error())
		b.report.Results = slices.DeleteFunc(b.report.Results, func(i Item) bool { return i.Status == Waiting })
	}
	return b.report
}

func (b *batch) plan(ctx context.Context, a *App, e catalog.Entry, filter string, opt runOptions) (p.Result, []p.Tool) {
	// Для экрана проверяем права точечного запуска отдельно от автозапуска.
	if opt.requests != nil || opt.target == e.ID {
		filter = e.ID
	}
	prev, cached := opt.cached[e.ID]
	if cached && prev.Status != "SKIP" {
		return prev, nil
	}
	if reason := a.blocked(e, filter); reason != "" {
		return skipped(reason), nil
	}
	words := a.Style.Module(e.ID, e.Translations)
	job := task{
		builtin: e.Builtin,
		heavy:   e.Execution != nil && e.Execution.Cost == "heavy",
		index:   len(b.report.Results),
		run:     func(sample *host.Sample) p.Result { return a.runOne(ctx, sample, e, words) },
	}
	if opt.requests != nil {
		b.byID[e.ID] = job
	}
	tools := a.missingTools(e, words)
	if len(tools) > 0 {
		return a.requires(tools), tools
	}
	if cached {
		return prev, nil
	}
	if opt.requests != nil && !a.Settings.Automatic(e) {
		return p.Result{Status: Manual, Message: a.Style.Text("run.manual")}, nil
	}
	b.tasks = append(b.tasks, job)
	return p.Result{Status: Waiting, Message: a.Style.Text("run.wait")}, nil
}

func (a *App) requires(tools []p.Tool) p.Result {
	var names []string
	var details []string
	for _, tool := range tools {
		names = append(names, tool.Binary)
		if pkg := tool.Packages[a.System.Distro]; pkg != "" {
			details = append(details, tool.Binary+" · "+pkg+" · "+tool.Description)
		}
	}
	r := skipped(a.Style.Text("required") + " " + strings.Join(names, ", "))
	r.Details = details
	return r
}

func skipped(reason string) p.Result { return p.Result{Status: "SKIP", Message: reason} }

func (a *App) missingTools(e catalog.Entry, words map[string]string) []p.Tool {
	var missing []p.Tool
	for _, tool := range e.Tools {
		if a.Manager.Available(tool.Binary) {
			continue
		}
		// SMART можно получить из кеша UDisks2 без прямого чтения устройства.
		if tool.Binary == "nvme" && slices.Contains(e.Requires, "storage.nvme.smart") && a.Manager.Available("busctl") && host.HasUDisks() {
			continue
		}
		if v := words["tool."+tool.Binary]; v != "" {
			tool.Description = v
		}
		missing = append(missing, tool)
	}
	return missing
}

func (b *batch) publish(notify func(Report)) {
	if notify == nil {
		return
	}
	r := b.report
	r.Results = slices.Clone(r.Results)
	notify(r)
}

type completion struct {
	index  int
	result p.Result
}

// Только координатор меняет отчёт. Завершение задачи меняет её строку, а не порядок.
func (b *batch) execute(ctx context.Context, system host.System, opt runOptions) {
	sample := &host.Sample{System: system, History: opt.history, Thermal: opt.thermal}
	journal := b.journalBatch()
	finished := make(chan completion, parallelism)
	var wg sync.WaitGroup
	defer wg.Wait()
	active := 0
	requests := opt.requests
	var completed []Item
	changed := true
	for ctx.Err() == nil {
		for active < parallelism && len(b.tasks) > 0 && ctx.Err() == nil {
			job := b.tasks[0]
			b.tasks = b.tasks[1:]
			active++
			b.report.Results[job.index].Running = true
			if b.app != nil {
				b.report.Results[job.index].Message = b.app.Style.Text("run.active")
			}
			input := sample
			if job.fresh {
				input = &host.Sample{System: system}
			}
			wg.Go(func() { finished <- completion{job.index, job.run(input)} })
		}
		if changed {
			b.publish(opt.notify)
		}
		if active == 0 && requests == nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case id, ok := <-requests:
			if !ok {
				requests = nil
				changed = false
				continue
			}
			changed = b.request(id)
		case done := <-finished:
			changed = true
			active--
			for _, ready := range journal.accept(done) {
				row := &b.report.Results[ready.index]
				row.Running = false
				row.Result = ready.result
				if opt.requests != nil && b.app != nil && b.app.Settings.History.Enabled {
					completed = append(completed, *row)
				}
			}
			if len(completed) > 0 && active == 0 && len(b.tasks) == 0 {
				b.record(ctx, history.Report, completed)
				completed = nil
			}
		}
	}
}

// Повторный запуск использует свежий замер и сохраняет остальные результаты.
func (b *batch) request(id string) bool {
	if member, group := strings.CutPrefix(id, "group:"); group {
		return b.requestGroup(member)
	}
	job, ok := b.byID[id]
	if !ok {
		return false
	}
	item := &b.report.Results[job.index]
	if item.Status == Waiting {
		return false
	}
	if len(item.Recommendations) > 0 {
		b.refreshTools()
		if len(item.Recommendations) > 0 {
			return true
		}
	}
	item.Result = p.Result{Status: Waiting}
	job.fresh = true
	b.tasks = append([]task{job}, b.tasks...)
	return true
}

func (b *batch) requestGroup(member string) bool {
	name := ""
	for _, item := range b.report.Results {
		if item.ID == member {
			name = item.Group
			break
		}
	}
	if name == "" {
		return false
	}
	changed := false
	for _, item := range b.report.Results {
		if item.Group == name && !b.byID[item.ID].heavy && b.request(item.ID) {
			changed = true
		}
	}
	return changed
}

// Одна программа может разблокировать несколько проверок. Остальные ждут явного запуска.
func (b *batch) refreshTools() {
	for i := range b.report.Results {
		item := &b.report.Results[i]
		if len(item.Recommendations) == 0 {
			continue
		}
		var missing []p.Tool
		for _, tool := range item.Recommendations {
			if !b.app.Manager.Available(tool.Binary) {
				missing = append(missing, tool)
			}
		}
		item.Recommendations = missing
		if len(missing) > 0 {
			item.Result = b.app.requires(missing)
		} else {
			item.Result = p.Result{Status: Manual, Message: b.app.Style.Text("run.manual")}
		}
	}
	b.report.collectTools(b.app.System.Distro)
}

func (r *Report) collectTools(distro string) {
	r.Recommendations = []p.Tool{}
	seen := map[string]bool{}
	for _, it := range r.Results {
		for _, tool := range it.Recommendations {
			key := tool.Binary + "@" + tool.Packages[distro]
			if !seen[key] {
				r.Recommendations = append(r.Recommendations, tool)
				seen[key] = true
			}
		}
	}
}
