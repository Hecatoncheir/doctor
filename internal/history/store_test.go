package history

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testStore(t *testing.T) Store {
	t.Helper()
	if err := Available(); err != nil {
		t.Skip(err)
	}
	return Store{File: filepath.Join(t.TempDir(), "Снимки и отчёты.sqlite")}
}

func TestRetention(t *testing.T) {
	s := testStore(t)
	ctx := t.Context()
	start := time.Unix(1800000000, 0).Truncate(time.Hour)
	save := func(h int, k string, v float64) {
		t.Helper()
		err := s.Save(ctx, start.Add(time.Duration(h)*time.Hour), k, []Row{{"cpu.load", "PASS", map[string]float64{"load": v}}})
		if err != nil {
			t.Fatal(err)
		}
	}
	assert := func(raw, avg, rep int) {
		t.Helper()
		i, err := s.Info(ctx)
		if err != nil || i.Samples != raw || i.Hourly != avg || i.Reports != rep || i.Manual != 1 {
			t.Fatal(i, err)
		}
	}
	save(0, Manual, 1)
	save(0, Sample, 2)
	save(0, Sample, 4)
	save(0, Report, 5)
	save(23, Report, 6)
	assert(2, 1, 2)
	save(24, Report, 7)
	assert(0, 1, 3)
	avg, err := s.Averages(ctx, 0)
	if err != nil || len(avg) != 1 || avg[0].Count != 2 || avg[0].Mean != 3 {
		t.Fatal(avg, err)
	}
	save(30*24, Report, 8)
	assert(0, 1, 4)
	save(30*24+1, Report, 9)
	assert(0, 0, 5)
	save(90*24, Report, 10)
	assert(0, 0, 5)
	_, stale, err := s.Preview(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	save(90*24, Report, 11)
	if stale(ctx) == nil {
		t.Fatal("устаревший план")
	}
	assert(0, 0, 6)
	_, clean, err := s.Preview(ctx, nil)
	if err != nil || clean == nil {
		t.Fatal(err)
	}
	if err = clean(ctx); err != nil {
		t.Fatal(err)
	}
	assert(0, 0, 0)
	if _, again, err := s.Preview(ctx, nil); err != nil || again != nil {
		t.Fatal(err)
	}
	if _, _, err = s.Preview(ctx, []string{"1); DELETE"}); err == nil {
		t.Fatal("недопустимый ID")
	}
	_, clean, err = s.Preview(ctx, []string{"1"})
	if err != nil || clean(ctx) != nil {
		t.Fatal(err)
	}
	if _, err = s.Read(ctx, 1); err == nil {
		t.Fatal("ручной снимок не удалён")
	}
}

func TestLimit(t *testing.T) {
	s := testStore(t)
	s.Policy.MiB = 1
	ctx := t.Context()
	rows := make([]Row, 4000)
	for i := range rows {
		rows[i] = Row{fmt.Sprintf("cpu.%d", i), "INFO", map[string]float64{"value": 100}}
	}
	for i, kind := range []string{Manual, Sample, Report, Report, Report, Report} {
		if err := s.Save(ctx, time.Unix(1800000000+int64(i), 0), kind, rows); err != nil {
			t.Fatal(err)
		}
	}
	list, err := s.List(ctx, 0)
	if err != nil || len(list) < 2 || len(list) >= 6 || list[0].ID != 6 || list[len(list)-1].ID != 1 {
		t.Fatal(list, err)
	}
	for range 6 {
		err = s.Save(ctx, time.Now(), Manual, rows)
		if err != nil && !errors.Is(err, ErrFull) {
			t.Fatal(err)
		}
	}
	if !errors.Is(err, ErrFull) {
		t.Fatal(err)
	}
	info, err := s.Info(ctx)
	if err != nil || info.Manual != 7 || info.Hourly+info.Samples+info.Reports != 0 || info.Warning == "" {
		t.Fatal(info, err)
	}
}

func TestDiff(t *testing.T) {
	before := []Row{{"x", "INFO", nil}, {"y", "PASS", nil}}
	after := []Row{{"z", "WARN", nil}, {"x", "INFO", map[string]float64{"x": 0}}}
	d := Diff(before, after)
	if len(d) != 3 || d[0].ID != "x" || d[1].After != nil || d[2].Before != nil || len(Diff(after, after)) != 0 {
		t.Fatal(d)
	}
	if !strings.Contains(Export(after, "markdown"), "x=0") || strings.Contains(Export([]Row{{ID: "<script>"}}, "html"), "<script>") {
		t.Fatal("экспорт")
	}
}
