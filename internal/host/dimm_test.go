package host

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDIMMAvailability(t *testing.T) {
	root := t.TempDir()
	if modules, err := dimms(root); err != nil || len(modules) != 0 {
		t.Fatal(modules, err)
	}
	if err := os.Mkdir(filepath.Join(root, "0-0"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := dimms(root); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatal(err)
	}
	slot := filepath.Join(root, "17-0")
	if err := os.Mkdir(slot, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := dimms(root); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	data := make([]byte, 21)
	data[0], data[1], data[12] = 17, 21, 128
	if err := os.WriteFile(filepath.Join(slot, "raw"), data, 0600); err != nil {
		t.Fatal(err)
	}
	modules, err := dimms(root)
	if err != nil || len(modules) != 1 || modules[0].Slot != "17-0" {
		t.Fatal(modules, err)
	}
}
