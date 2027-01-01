package host

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestRAM(t *testing.T) {
	v := memInfo("MemTotal: 1024 kB\nMemAvailable: 0 kB\nCached: 321 kB\nBuffers: broken kB\n")
	m, err := ram(v)
	if err != nil || m.Total != 1<<20 || m.Available != 0 || *m.Cached != 321*1024 || m.Buffers != nil {
		t.Fatal(m, err)
	}
	delete(v, "MemAvailable")
	if _, err = ram(v); err == nil {
		t.Fatal("нет MemAvailable")
	}
	a, b := uint64(2), uint64(5)
	if *pageDelta(&a, &b) != 3*uint64(os.Getpagesize()) || pageDelta(nil, &b) != nil || pageDelta(&b, &a) != nil {
		t.Fatal("счётчики подкачки")
	}
	if oomMessages("oom-kill: ...\nOut of memory: Killed process 133\nMemory cgroup out of memory: Killed process 111\n") != 2 {
		t.Fatal("подсчёт OOM")
	}
}

func TestZRAM(t *testing.T) {
	root := t.TempDir()
	for k, v := range map[string]string{"disksize": "8192", "mm_stat": "5000 2000 2500 0 0", "comp_algorithm": "lz4 [zstd]"} {
		writeStorageFile(t, filepath.Join(root, "zram1", k), v)
	}
	d, err := zram(root)
	if err != nil || len(d) != 1 || d[0].Original != 5000 || d[0].Allocated != 2500 || d[0].Compressed != 2000 || d[0].Algorithm != "zstd" {
		t.Fatal(d, err)
	}
	writeStorageFile(t, filepath.Join(root, "zram1/mm_stat"), "broken")
	if _, err = zram(root); err == nil {
		t.Fatal("неполные данные")
	}
}

func TestDIMM(t *testing.T) {
	b := make([]byte, 92)
	b[0], b[1], b[18] = 17, 92, 0x22
	binary.LittleEndian.PutUint16(b[12:], 0x7fff)
	binary.LittleEndian.PutUint32(b[28:], 32768)
	binary.LittleEndian.PutUint16(b[21:], 0xffff)
	binary.LittleEndian.PutUint32(b[84:], 6400)
	binary.LittleEndian.PutUint16(b[32:], 6000)
	if d, ok := parseDIMM(b); !ok || d.Size != 32<<30 || d.Type != "DDR5" || d.Speed != 6400 || d.Configured != 6000 {
		t.Fatal(d)
	}
	if _, ok := parseDIMM(b[:27]); ok {
		t.Fatal("неполная запись")
	}
}

func TestRSSHistory(t *testing.T) {
	h := RSSHistory{}
	for i := range 6 {
		h.add(rssFrame{time.Unix(int64(i*30), 0), map[int]procSample{
			1: {pid: 1, started: 1, name: "one", rss: uint64(i + 1)},
			2: {pid: 2, started: uint64(i), name: "two"},
		}})
	}
	r := h.series()
	if r.Samples != 5 || r.Seconds != 120 || len(r.Processes) != 1 || r.Processes[0].RSS != [5]uint64{2, 3, 4, 5, 6} {
		t.Fatal(r)
	}
}

func TestLargeNeedsExplicitRun(t *testing.T) {
	if ValidateSource(p.Manifest{}, "storage.large") == nil {
		t.Fatal("обход без heavy")
	}
	if ValidateSource(p.Manifest{Execution: &p.Execution{Cost: "heavy"}}, "storage.large") != nil {
		t.Fatal("отказ для heavy")
	}
}

func TestSwapDevices(t *testing.T) {
	const device = "/dev/zram0 partition 200 100 100\n"
	if v := onlyZRAM(device); v == nil || !*v {
		t.Fatal(v)
	}
	for _, data := range []string{device + "/swap file 300 50 0", "/dev/sda1 partition 200 90 2", "/dev/zramA partition 200 100 100"} {
		if v := onlyZRAM(data); v == nil || *v {
			t.Fatal(data)
		}
	}
	if onlyZRAM("Filename Type Size Used Priority") != nil || onlyZRAM("broken") != nil {
		t.Fatal("неполные данные")
	}
}
