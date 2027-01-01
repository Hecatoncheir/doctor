package catalog

import (
	"context"
	"os"
	"testing"
	"testing/fstest"

	"github.com/Hecatoncheir/doctor/internal/wasm"
)

func TestScanOrderAndCancellation(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	data, err := os.ReadFile("../../builtin/storage-space.wasm")
	if err != nil {
		t.Fatal(err)
	}
	e, err := wasm.New(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close(t.Context())
	files := fstest.MapFS{
		"z.wasm":     {Data: data},
		"dir/y.wasm": {Data: data},
		"bad.wasm":   {Data: []byte("broken")},
		"a.wasm":     {Data: data},
	}
	c := Catalog{Engine: e}
	c.Scan(t.Context(), files, "", false)
	if len(c.Errors) != 3 || len(c.Entries) != 1 || c.Entries[0].Source != "a.wasm" {
		t.Fatal(c.Errors, c.Entries)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	c = Catalog{Engine: e}
	c.Scan(ctx, files, "", false)
	if len(c.Entries) != 0 || len(c.Errors) != 1 || c.Errors[0] != context.Canceled.Error() {
		t.Fatal(c.Errors)
	}
}
