package app

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestObservation(t *testing.T) {
	read := func() Report {
		var row Item
		row.Status = "INFO"
		return Report{Results: []Item{row}}
	}
	r, err := observe(t.Context(), 8*time.Millisecond, 5*time.Millisecond, read)
	if err != nil || r.Samples < 2 || r.ElapsedMS < 8 || len(r.Timeline) != r.Samples {
		t.Fatal(r, err)
	}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	_, err = observe(ctx, time.Minute, time.Minute, func() Report { stop(); return read() })
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	r, err = observe(t.Context(), time.Minute, time.Minute, func() Report {
		r := read()
		r.Results[0].Status = "UNKNOWN"
		return r
	})
	if err != nil || r.Samples != 0 || len(r.Timeline) != 1 {
		t.Fatal(r, err)
	}
}
