package app

import (
	"strings"

	"github.com/Hecatoncheir/doctor/internal/presentation"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// Связываем только встроенные проверки из одного host.Sample.
// Ручные повторы и результаты из кеша не попадают в начальную очередь.
type journalBatch struct {
	pending map[int]string
	reports map[string]p.Result
	kernel  *completion
	style   presentation.Style
}

func (b *batch) journalBatch() *journalBatch {
	if b.app == nil {
		return nil
	}
	pending := map[int]string{}
	kernel := false
	for _, job := range b.tasks {
		if !job.builtin || job.fresh {
			continue
		}
		id := b.report.Results[job.index].ID
		switch id {
		case "system.kernel":
			kernel = true
		case "graphics.drm", "hardware.dualsense":
		default:
			continue
		}
		pending[job.index] = id
	}
	if !kernel || len(pending) < 2 {
		return nil
	}
	return &journalBatch{pending: pending, reports: map[string]p.Result{}, style: b.app.Style}
}

// Ждём итогов профильных проверок перед публикацией единственного
// окончательного результата system.kernel, независимо от порядка завершения.
func (j *journalBatch) accept(done completion) []completion {
	if j == nil || j.pending[done.index] == "" {
		return []completion{done}
	}
	id := j.pending[done.index]
	delete(j.pending, done.index)
	var ready []completion
	if id == "system.kernel" {
		j.kernel = &done
	} else {
		j.reports[id] = done.result
		ready = append(ready, done)
	}
	if len(j.pending) == 0 && j.kernel != nil {
		j.link(&j.kernel.result)
		ready = append(ready, *j.kernel)
	}
	return ready
}

func journalCount(r p.Result, key string) float64 {
	for _, m := range r.Metrics {
		if m.Key == key {
			return m.Value
		}
	}
	return 0
}

func (j *journalBatch) link(kernel *p.Result) {
	remaining := journalCount(*kernel, "kernel.alerts")
	if kernel.Status != "WARN" || remaining <= 0 {
		return
	}
	var linked []string
	for _, pair := range []struct{ id, group, metric string }{
		{"graphics.drm", "kernel.flip", "drm.flip"},
		{"hardware.dualsense", "kernel.dualsense", "dualsense.crc"},
	} {
		other := j.reports[pair.id]
		count := journalCount(*kernel, pair.group)
		if other.Status != "WARN" || count <= 0 || journalCount(other, pair.metric) != count {
			continue
		}
		remaining -= count
		linked = append(linked, pair.id)
	}
	if len(linked) == 0 {
		return
	}
	if remaining == 0 {
		kernel.Status = "INFO"
		kernel.Details = append([]string{"WARN · " + kernel.Message}, kernel.Details...)
		kernel.Message = j.style.Text("journal.grouped") + " · " + strings.Join(linked, ", ")
		return
	}
	kernel.Details = append(kernel.Details, j.style.Text("journal.related")+" · "+strings.Join(linked, ", "))
}
