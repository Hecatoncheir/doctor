package host

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func writeStorageFile(t *testing.T, path, value string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestNVMeFallback(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nvme0")
	for k, v := range map[string]string{"model": "SSD", "state": "live", "hwmon1/name": "nvme", "hwmon1/temp1_input": "63850", "hwmon1/temp1_max": "71850", "hwmon1/temp1_crit": "invalid"} {
		writeStorageFile(t, filepath.Join(dir, k), v)
	}
	d := nvmeController(dir)
	if d.State != "live" || d.Controller != "nvme0" || d.Temperature == nil || *d.Temperature != 63.85 || d.Max == nil || *d.Max != 71.85 || d.Critical != nil {
		t.Fatal(d)
	}
}

func TestDecodeATA(t *testing.T) {
	data := []byte(`{"serial_number":"SECRET","smart_status":{"passed":false},"temperature":{"current":39},"ata_smart_attributes":{"table":[
	{"id":5,"raw":{"value":3}},{"id":197,"raw":{"value":0}},{"id":198,"raw":{"value":1}},{"id":199,"raw":{"value":44}}]}}`)
	var v p.ATAHealth
	decodeATA(&v, data, 8)
	if v.Error != "" || *v.Passed || *v.Temperature != 39 || *v.Reallocated != 3 || *v.Pending != 0 || *v.Uncorrectable != 1 || *v.CRC != 44 || v.ExitCode != 8 {
		t.Fatal(v)
	}
	raw, _ := json.Marshal(v)
	if strings.Contains(string(raw), "SECRET") {
		t.Fatal(string(raw))
	}
	for code, expected := range map[int]string{0: "invalid", 2: "unavailable", 3: "standby", 5: "power_unknown"} {
		var v p.ATAHealth
		decodeATA(&v, []byte("broken"), code)
		if v.Error != expected {
			t.Fatal(v)
		}
	}
}

func TestStoragePatterns(t *testing.T) {
	events := storageErrors("I/O error, dev sda, sector 128\nBuffer I/O error on dev sda1\nEXT4-fs error (device sda1)\nnvme nvme0: I/O 24 QID 5 timeout\nata1.00: failed command: READ FPDMA QUEUED\nEXT4-fs (sda): mounted filesystem\n[drm] Flip event timeout\n")
	if len(events) != 4 || events["io"] != 2 || events["filesystem"] != 1 || events["ata"] != 1 || events["nvme"] != 1 {
		t.Fatal(events)
	}
}

func TestFstabPrivacy(t *testing.T) {
	entries := `# local
UUID=secret / ext4 defaults 0 1
/dev/sdb /home/private ext4 nofail 0 1
/dev/sdc /mnt ext4 noauto 0 1
server:/home /vol nfs credentials=secret
/dev/sdd none swap sw 0 0
/dev/sde /boot vfat defaults
/dev/sdf
/dev/sdg /data ext4 defaults
`
	mounts := "1 2 8:1 / / rw - ext4 /dev/sda1 rw\n2 1 8:2 / /boot rw - vfat /dev/sdx rw"
	resolve := func(path string) (string, error) {
		switch path {
		case "/dev/disk/by-uuid/secret":
			return "/dev/sda1", nil
		case "/dev/sdb":
			return "", os.ErrNotExist
		case "/dev/sdg":
			return "", os.ErrPermission
		}
		return path, nil
	}
	v := parseFstab(entries, mounts, resolve)
	if len(v) != 5 || !*v[0].Matches || *v[1].Present || !v[1].Optional || *v[2].Matches || !v[3].Invalid || v[4].Present != nil {
		t.Fatal(v)
	}
	raw, _ := json.Marshal(v)
	if strings.Contains(string(raw), "secret") || strings.Contains(string(raw), "private") {
		t.Fatal(string(raw))
	}
}

func TestBtrfsStats(t *testing.T) {
	stats := deviceStats(`[/dev/sda3].write_io_errs 0
[/dev/sda3].read_io_errs 4
[/dev/sda3].flush_io_errs 0
[/dev/sda3].corruption_errs 1
[/dev/sda3].generation_errs 0
[/dev/sdb3].read_io_errs 7`)
	if stats["read_io_errs"] != 11 || stats["corruption_errs"] != 1 || deviceStats("bad") != nil {
		t.Fatal(stats)
	}
	status, issue := scrubStatus("Status: finished\nError summary: no errors found\n")
	if status != "finished" || issue == nil || *issue {
		t.Fatal(status, issue)
	}
	status, issue = scrubStatus("Status: running\nError summary: csum=72")
	if status != "running" || issue == nil || !*issue {
		t.Fatal(status, issue)
	}
	if _, bad := scrubStatus("unavailable"); bad != nil {
		t.Fatal("Ложный результат scrub")
	}
}

func TestSnapshotSpace(t *testing.T) {
	ids := snapshotIDs("ID 302 gen 9 path SECRET\nID 303 gen 11 path dir")
	if len(ids) != 2 || snapshotIDs("invalid") != nil {
		t.Fatal(ids)
	}
	v := exclusiveBytes(ids, "qgroupid rfer excl\n0/302 500 100\n0/303 400 90\n0/400 20 30\n1/302 100 50")
	if v == nil || *v != 190 || exclusiveBytes(ids, "0/302 500 100") != nil {
		t.Fatal(v)
	}
}
