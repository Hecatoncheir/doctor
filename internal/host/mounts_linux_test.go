package host

import (
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
	"os"
	"path/filepath"
	"testing"
)

func TestMountInfo(t *testing.T) {
	m, ok := parseMount(`11 44 259:1 / /run/media/user/My\040Disk ro,noexec shared:2 - ext4 /dev/nvme0n1p2 ro`)
	if !ok || !m.ReadOnly || m.Path != "/run/media/user/My Disk" || mountLabel(m.Path) != "/run/media/…" || m.Device != "259:1" {
		t.Fatal(m)
	}
	for _, line := range []string{"", "42 1 0:5 / /proc rw - proc proc rw", "1 2 0:5 / /home rw - nfs server:/vol rw"} {
		if _, ok := parseMount(line); ok {
			t.Fatal(line)
		}
	}
}

func TestDiskCounters(t *testing.T) {
	v, ok := diskCounters("3 0 42 100 4 0 32 19 0 82 110")
	if !ok || v.Reads != 3 || v.ReadSectors != 42 || v.ReadMS != 100 || v.Writes != 4 || v.WriteSectors != 32 || v.WriteMS != 19 {
		t.Fatal(v)
	}
	for _, line := range []string{"", "1 2 3", "1 0 0 err 4 0 0 0"} {
		if _, ok := diskCounters(line); ok {
			t.Fatal(line)
		}
	}
}

func TestDiskPaths(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"ata2/sda", "usb1/sdb", "ata3/sdc1"} {
		path := filepath.Join(root, "bus", name)
		writeStorageFile(t, filepath.Join(path, "device/type"), "0")
		if err := os.Symlink(path, filepath.Join(root, filepath.Base(path))); err != nil {
			t.Fatal(err)
		}
	}
	if paths := ataDevices(root); len(paths) != 1 || filepath.Base(paths[0]) != "sda" {
		t.Fatal(paths)
	}
	dir := filepath.Join(root, "bus/ata2/sda")
	writeStorageFile(t, filepath.Join(dir, "queue/discard_max_bytes"), "512")
	writeStorageFile(t, filepath.Join(dir, "sda1/partition"), "1")
	if err := os.Symlink(filepath.Join(dir, "sda1"), filepath.Join(root, "8:1")); err != nil {
		t.Fatal(err)
	}
	rows := trimVolumes("1 2 8:1 / / rw - ext4 /dev/sda1 rw,discard\n1 2 8:2 / /home ro - ext4 /dev/sdb1 ro\n1 2 8:3 / /data rw - ext4 /dev/sdc1 rw,nodiscard", root)
	if len(rows) != 2 || !rows[0].Online || *rows[0].DiscardMax != 512 || rows[1].Online || rows[1].DiscardMax != nil {
		t.Fatal(rows)
	}
}

func TestSmartctlPermission(t *testing.T) {
	dir := t.TempDir()
	script := `#!/bin/sh
echo '{"smartctl":{"messages":[{"string":"Permission denied"}]}}'
exit 2
`
	if err := os.WriteFile(filepath.Join(dir, "smartctl"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	v := p.ATAHealth{Device: "sda"}
	readATA(t.Context(), &v)
	if v.Error != "permission" {
		t.Fatal(v)
	}
}
