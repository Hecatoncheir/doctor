package reclaim

import (
	"os"
	"path/filepath"
	"testing"
)

func TestActualFiles(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "archive")
	if err := os.WriteFile(name, []byte("pkg"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(name, 1<<25); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	files := Files{}
	files.Add("pacman", info)
	files.Add("yay", info)
	if len(files) != 1 {
		t.Fatal(files)
	}
	for _, v := range files {
		if v.source != "pacman" || v.bytes >= 1<<25 {
			t.Fatal(v)
		}
	}
	if err = os.Link(name, name+".link"); err != nil {
		t.Fatal(err)
	}
	info, err = os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	files = Files{}
	files.Add("pacman", info)
	if len(files) != 0 {
		t.Fatal(files)
	}
}
