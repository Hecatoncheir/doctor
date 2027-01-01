package wasm

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"testing"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestManifestCache(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("LocalAppData", dir)
	data, err := os.ReadFile("../../builtin/storage-space.wasm")
	if err != nil {
		t.Fatal(err)
	}
	path := manifestPath(sha256.Sum256(data))
	if !strings.HasPrefix(path, dir+string(os.PathSeparator)) {
		t.Fatal(path)
	}
	e, err := New(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close(t.Context())
	file := filepath.Join(dir, "check.wasm")
	if err := os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	load := func() *Module {
		t.Helper()
		m, err := e.LoadFile(t.Context(), os.DirFS(dir), "check.wasm")
		if err != nil || m.ID != "storage.space" {
			t.Fatal(m, err)
		}
		return m
	}
	load()
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	load()
	after, err := os.Stat(path)
	if err != nil || !os.SameFile(before, after) {
		t.Fatal("кеш не переиспользован", err)
	}
	for _, bad := range []string{"{", `{"api":2,"id":"bad.test","version":"1","name":"API2"}`} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		load()
	}
	m := load()
	if err := os.WriteFile(file, fixture(nil, 0), 0600); err != nil {
		t.Fatal(err)
	}
	if r := e.Check(t.Context(), m, p.Input{}); r.Status != "ERROR" || !strings.Contains(r.Message, "изменился") {
		t.Fatal(r)
	}
	if _, err := e.LoadFile(t.Context(), os.DirFS(dir), "check.wasm"); err == nil {
		t.Fatal("устаревший кеш")
	}
}
