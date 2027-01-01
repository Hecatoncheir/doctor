package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Hecatoncheir/doctor/internal/host"
)

// Отдельный длительный тест в одноразовой VM. Обычная серия тестов не создаёт нагрузку.
func TestRSSLoad(t *testing.T) {
	if os.Getenv("DOCTOR_VM_RSS") != "1" {
		t.Skip("запускается явно в виртуальной машине")
	}
	a := newTestApp(t)
	a.Scan(t.Context(), bundled, "", true)
	var history host.RSSHistory
	var blocks [][]byte
	for _, e := range a.Entries {
		if e.ID != "memory.growth" {
			continue
		}
		for i := 0; i <= 8; i++ {
			if i > 0 {
				if i <= 4 {
					data := make([]byte, 48<<20)
					for j := 0; j < len(data); j += 4096 {
						data[j] = 1
					}
					blocks = append(blocks, data)
				}
				time.Sleep(31 * time.Second)
			}
			sample := host.Sample{System: a.System, History: &history}
			input, err := sample.Input(t.Context(), e.Manifest)
			if err != nil {
				t.Fatal(err)
			}
			r := a.Engine.Check(t.Context(), e.Module, input)
			t.Log(i, r.Status, r.Message)
			found := strings.Contains(strings.Join(r.Details, " "), fmt.Sprintf("PID %d ·", os.Getpid()))
			if i == 4 && (!found || r.Status != "WARN") {
				t.Fatal("не обнаружен рост", r)
			}
			if i == 8 && (found || r.Status == "UNKNOWN" || r.Status == "ERROR") {
				t.Fatal("не распознано плато", r)
			}
			runtime.KeepAlive(blocks)
		}
		return
	}
	t.Fatal("не найден memory.growth")
}
