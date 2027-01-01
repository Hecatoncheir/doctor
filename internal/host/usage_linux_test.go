package host

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestDirectorySizes(t *testing.T) {
	home := t.TempDir()
	writeStorageFile(t, filepath.Join(home, "one/data"), "file")
	writeStorageFile(t, filepath.Join(home, "nested/mount/file"), "ignore")
	if err := os.Mkdir(filepath.Join(home, "two"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(filepath.Join(home, "one/data"), filepath.Join(home, "two/alias")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/", filepath.Join(home, "one/external")); err != nil {
		t.Fatal(err)
	}
	result, err := directorySizes(t.Context(), home, map[string]bool{filepath.Join(home, "nested"): true})
	if err != nil || result.Count != 2 || len(result.Largest) != 2 || result.Skipped != 0 {
		t.Fatal(err, result)
	}
	var expected uint64
	for _, path := range []string{"one", "two", "one/data"} {
		var st unix.Stat_t
		if err := unix.Stat(filepath.Join(home, path), &st); err != nil {
			t.Fatal(err)
		}
		expected += uint64(st.Blocks) * 512
	}
	if expected != result.Bytes {
		t.Fatal(expected, result)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := directorySizes(ctx, home, nil); err != context.Canceled {
		t.Fatal(err)
	}
}

func TestDeletedHardlinks(t *testing.T) {
	root := t.TempDir()
	file, err := os.CreateTemp(root, "unlinked")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err = file.WriteString("example"); err != nil {
		t.Fatal(err)
	}
	var st unix.Stat_t
	if err = unix.Fstat(int(file.Fd()), &st); err != nil {
		t.Fatal(err)
	}
	if err = os.Remove(file.Name()); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "42", "fd")
	if err = os.MkdirAll(filepath.Dir(dir), 0700); err != nil {
		t.Fatal(err)
	}
	// Реальные дескрипторы обеспечивают поведение ядра для удалённого файла.
	if err = os.Symlink("/proc/self/fd", dir); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(filepath.Dir(dir), filepath.Join(root, "43")); err != nil {
		t.Fatal(err)
	}
	r, err := openDeleted(t.Context(), root, map[uint64]bool{st.Dev: true})
	if err != nil || r.Count != 1 || r.Bytes != uint64(st.Blocks)*512 || r.Largest[0].Label != "PID 42" {
		t.Fatal(err, r)
	}
	r, err = openDeleted(t.Context(), root, nil)
	if err != nil || r.Count != 0 {
		t.Fatal(err, r)
	}
}

func TestNestedDirectories(t *testing.T) {
	root := t.TempDir()
	writeStorageFile(t, filepath.Join(root, "top/a/b/c/d/file"), "data")
	writeStorageFile(t, filepath.Join(root, "top/mount/file"), "ignore")
	if err := os.Symlink("/", filepath.Join(root, "top/a/link")); err != nil {
		t.Fatal(err)
	}
	r, err := directorySizes(t.Context(), root, map[string]bool{filepath.Join(root, "top/mount"): true})
	if err != nil || r.Count != 1 || len(r.Nested) != 3 || r.Nested[2].Label != "~/top/a/b/c" || r.Bytes != r.Largest[0].Bytes || r.Nested[2].Bytes == 0 {
		t.Fatal(err, r)
	}
	for i := range 15 {
		writeStorageFile(t, filepath.Join(root, "top", string(rune('e'+i)), "file"), "data")
	}
	r, err = directorySizes(t.Context(), root, nil)
	if err != nil || len(r.Nested) != 12 {
		t.Fatal(err, r)
	}
}
