package host

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEventPrivacy(t *testing.T) {
	raw := `{"__REALTIME_TIMESTAMP":"3000000","_TRANSPORT":"kernel","MESSAGE":"watchdog: soft lockup user_secret","PRIORITY":"3"}
{"__REALTIME_TIMESTAMP":"1000000","_TRANSPORT":"kernel","MESSAGE":"watchdog: soft lockup","PRIORITY":"3"}
{"__REALTIME_TIMESTAMP":"4000000","MESSAGE_ID":"fc2e22bc6ee647b6b90729ab34a250b1","PRIORITY":"3"}
{"__REALTIME_TIMESTAMP":"5000000","MESSAGE":"user_secret","PRIORITY":"6"}`
	groups, err := parseJournal([]byte(raw), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"system.kernel", "system.watchdog"} {
		v := groups[id]
		if len(v) != 1 || v[0].Count != 2 || v[0].First != "1970-01-01T00:00:01Z" || v[0].Last != "1970-01-01T00:00:03Z" {
			t.Fatal(v)
		}
	}
	out, _ := json.Marshal(groups)
	if strings.Contains(string(out), "secret") || len(groups["system.journal"]) != 1 || len(groups["system.coredumps"]) != 1 {
		t.Fatal(string(out))
	}
	for _, bad := range []string{"", "{}", raw + "\n{"} {
		if _, err := parseJournal([]byte(bad), nil); err == nil {
			t.Fatal("принята неполная выборка")
		}
	}
}

func TestKernelKind(t *testing.T) {
	if kernelKind("rtw89_8852ce: failed to setup pci mapping") != "rtw89" || kernelKind("virt/tdx: tdx") != "virt/tdx" {
		t.Fatal("не выделены группы ошибок драйвера и виртуализации")
	}
}

func TestUnitSources(t *testing.T) {
	v, err := unitState("a.timer loaded active waiting\nb.timer loaded failed failed")
	if err != nil || v.Total != 2 || len(v.Failed) != 1 || v.Failed[0] != "b.timer" {
		t.Fatal(v, err)
	}
	if _, err := unitState("invalid"); err == nil {
		t.Fatal("ошибка формата")
	}
	b, err := parseBoot("UserspaceTimestampMonotonic=1500000\nFinishTimestampMonotonic=3000000")
	if err != nil || b.Total != 3 || b.Userspace != 1.5 {
		t.Fatal(b, err)
	}
	if _, err = parseBoot("FinishTimestampMonotonic=0"); err == nil {
		t.Fatal("незавершённая загрузка")
	}
	units, err := parseBlame("3min 3.25s first.service\n1s a.target\n56ms second.service")
	if err != nil || len(units) != 2 || units[0].Seconds != 183.25 || units[1].Seconds != 0.056 {
		t.Fatal(units, err)
	}
	if _, err = parseBlame("?? a.service"); err == nil {
		t.Fatal("неверное время")
	}
}

func TestProcessSources(t *testing.T) {
	root := t.TempDir()
	write := func(file, data string) {
		t.Helper()
		path := filepath.Join(root, file)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := resourceLimits(root); err == nil {
		t.Fatal("нет лимитов")
	}
	if _, err := processFlags(t.Context(), root, true); err == nil {
		t.Fatal("нет процессов")
	}
	write("sys/fs/file-nr", "40 2 100")
	write("sys/kernel/threads-max", "500")
	write("loadavg", "0 0 0 1/200 3")
	lim, err := resourceLimits(root)
	if err != nil || lim.Files.Used != 38 || lim.Threads.Used != 200 {
		t.Fatal(lim, err)
	}
	write("1/stat", "1 (x) y) Z 0")
	write("2/stat", "2 (z) R 1")
	write("1/maps", "abc-de0 r-xp 0 00:01 1 /lib/a.so.2 (deleted)\n")
	write("2/maps", "abc-de0 r--p 0 00:01 1 /lib/b.so (deleted)\n")
	for _, libs := range []bool{false, true} {
		v, err := processFlags(t.Context(), root, libs)
		if err != nil || v.Checked != 2 || v.Count != 1 || v.PIDs[0] != 1 {
			t.Fatal(v, err)
		}
	}
}

func TestPlatformTDX(t *testing.T) {
	if cpuVendor("processor : 0\nvendor_id\t: AuthenticAMD\n") != "AuthenticAMD" || cpuVendor("model name: AuthenticAMD") != "" {
		t.Fatal("неверный производитель")
	}
	if kernelKind("virt/tdx: tdx not supported by the host platform") != "virt/tdx: unsupported" || kernelKind("virt/tdx: tdx not supported by the host platform: failure") != "virt/tdx" {
		t.Fatal("слишком широкое правило TDX")
	}
}

func TestRestartMappings(t *testing.T) {
	root := t.TempDir()
	write := func(file, data string) {
		dir := filepath.Join(root, filepath.Dir(file))
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, file), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("12/comm", "app\x1bname\n")
	entry := "ab-cd r-xp 0 00:01 1 /private/secret/liba.so.12 (deleted)\n"
	write("12/maps", entry+entry+"ab-cd r-xp 0 00:01 1 /private/secret/libb.so (deleted)\n")
	write("13/maps", "ab-cd r--p 0 00:01 1 /etc/ld.so.cache (deleted)\n")
	write("14/comm", "vanished")
	write("15/maps/dir", "unreadable")
	v, err := processFlags(t.Context(), root, true)
	if err != nil || v.Count != 1 || v.Checked != 2 || v.Skipped != 1 || len(v.Mappings) != 1 {
		t.Fatal(v, err)
	}
	m := v.Mappings[0]
	if m.PID != 12 || m.Name != "app name" || strings.Join(m.Libraries, ",") != "liba.so.12,libb.so" {
		t.Fatal(m)
	}
}

func TestGamepadAndFlipClassification(t *testing.T) {
	for msg, want := range map[string]string{
		"playstation 0005:054c:0ce6.0008: dualsense input crc's check failed":                          "DualSense CRC (Bluetooth)",
		"playstation 0003:054c:0ce6.0008: dualsense input crc's check failed":                          "DualSense CRC (USB)",
		"dualsense input crc's check failed":                                                           "DualSense CRC",
		"bluetooth: hci0: timeout":                                                                     "bluetooth",
		"usb 1-3: usb disconnect":                                                                      "usb",
		"[drm:nv_drm_atomic_commit [nvidia_drm]] *error* [gpu id 0x0000] flip event timeout on head 1": "NVIDIA DRM Flip timeout",
		"nvrm: xid (pci:01:00): 42, gpu":                                                               "gpu",
	} {
		if got := kernelKind(msg); got != want {
			t.Errorf("%s → %s", msg, got)
		}
	}
}

func TestCriticalWait(t *testing.T) {
	if v := criticalWait("graphical.target @22s\n   └─NetworkManager-wait-online.service @1s +21s\n"); v == nil || !*v {
		t.Fatal(v)
	}
	if v := criticalWait("graphical.target @2s\n└─other-NetworkManager-wait-online.service"); v == nil || *v {
		t.Fatal(v)
	}
	if criticalWait("Failed to connect") != nil {
		t.Fatal("неполное дерево")
	}
}

func TestShortWaitOutsideTopTen(t *testing.T) {
	units, err := parseBlame(strings.Repeat("3s other.service\n", 12) + "10ms NetworkManager-wait-online.service\n")
	if err != nil || len(units) != 11 || units[10].Seconds != .01 {
		t.Fatal(units, err)
	}
	if v := criticalWait("graphical.target @22s\n   \x60-NetworkManager-wait-online.service @1s +21s\n"); v == nil || !*v {
		t.Fatal(v)
	}
}
