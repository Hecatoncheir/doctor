package host

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
)

func TestCachedSMART(t *testing.T) {
	props := []byte(`{"data":[{"SmartUpdated":{"data":100},"SmartCriticalWarning":{"data":["degraded","readonly"]}}]}`)
	attrs := []byte(`{"data":[{"avail_spare":{"data":100},"spare_thresh":{"data":10},"media_errors":{"data":0},"percent_used":{"data":5},"serial":{"data":"private"}}]}`)
	var d facts.NVMe
	d.Error = "permission"
	useCachedSMART(&d, props, attrs, time.Unix(1900, 0))
	if d.Error != "" || *d.CacheAge != 1800 || *d.SMART.Warning != 12 || *d.SMART.Used != 5 || *d.SMART.MediaErrors != "0" {
		t.Fatal(d)
	}
	data, _ := json.Marshal(d)
	if strings.Contains(string(data), "private") {
		t.Fatal("утечка идентификатора")
	}
	var stale facts.NVMe
	useCachedSMART(&stale, props, attrs, time.Unix(1901, 0))
	if stale.Error != "stale" || stale.SMART != nil {
		t.Fatal(stale)
	}
	for _, bad := range []string{"{}", `{"data":[{}]}`, `{"data":[{"SmartUpdated":{"data":201}}]}`} {
		var denied facts.NVMe
		denied.Error = "permission"
		useCachedSMART(&denied, []byte(bad), attrs, time.Unix(200, 0))
		if denied.Error != "permission" || denied.SMART != nil {
			t.Fatal(denied)
		}
	}
	partial, _, err := parseCachedSMART([]byte(`{"data":[{"SmartUpdated":{"data":100},"SmartCriticalWarning":{"data":[]}}]}`), []byte(`{"data":[{}]}`), time.Unix(200, 0))
	if err != nil || *partial.Warning != 0 || partial.MediaErrors != nil {
		t.Fatal(partial, err)
	}
}

func TestUSBProductHistory(t *testing.T) {
	var data strings.Builder
	for i, msg := range []string{"Product: Gamepad", "SerialNumber: private", "USB disconnect, device number 2", "new high-speed USB device", "Product: Audio", "USB disconnect", "USB disconnect"} {
		fmt.Fprintf(&data, "{\"__REALTIME_TIMESTAMP\":\"%d\",\"_TRANSPORT\":\"kernel\",\"MESSAGE\":\"usb 1-2.1: %s\"}\n", i+1, msg)
	}
	g, err := parseJournal([]byte(data.String()), nil)
	list := g["hardware.usb.events"]
	if err != nil || len(list) != 3 || list[0].Kind != "1-2.1 · Gamepad" || list[1].Kind != "1-2.1 · Audio" || list[2].Kind != "1-2.1" {
		t.Fatal(list, err)
	}
}

func TestBootSamples(t *testing.T) {
	current := eventGroups{"system.kernel": {{Kind: "rtw89"}, {Kind: "bluetooth"}}}
	get := func(_ context.Context, _ *strings.Builder, offset int) (eventGroups, error) {
		if offset == -2 {
			return nil, os.ErrPermission
		}
		return eventGroups{"system.kernel": {{Kind: "bluetooth", Count: 10}}, "limited": {{}}}, nil
	}
	r := compareBoots(t.Context(), current, get)
	if *r[0].Compared != 2 || r[0].Seen != 0 || r[0].Limited != 2 || r[1].Seen != 2 || current["system.kernel"][0].Compared != nil {
		t.Fatal(r)
	}
	r = compareBoots(t.Context(), current, func(context.Context, *strings.Builder, int) (eventGroups, error) { return nil, os.ErrPermission })
	if *r[0].Compared != 0 {
		t.Fatal(r)
	}
}

func TestPCIResourceFailure(t *testing.T) {
	const id = "0000:06:00.0"
	faults := pciFailures("pci " + id + ": BAR 2 [mem size 0x100000]: failed to assign\npci " + id + ": BAR 2 [mem size 0x100000]: can't assign; no space\nrtw89_8852ce " + id + ": probe with driver rtw89_8852ce failed with error -5\npci 0000:03:09.0: bridge window [io size 0x1000]: failed to assign")
	dir := t.TempDir()
	path := filepath.Join(dir, id)
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	report, err := pciReport(dir, faults, nil)
	if err != nil || len(report) != 2 || report[0].State != "probe_failed" || report[0].Name != id+" · BAR 2 · rtw89_8852ce" || report[1].State != "removed" {
		t.Fatal(report, err)
	}
	if err := os.Symlink("../driver", filepath.Join(path, "driver")); err != nil {
		t.Skip(err)
	}
	delete(faults, "0000:03:09.0")
	report, err = pciReport(dir, faults, nil)
	if err != nil || report[0].State != "bound" {
		t.Fatal(report, err)
	}
}

func TestPacnewPrivacy(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "locale.gen")
	write := func(name, value string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(path, "private UTF-8\n")
	next := path + ".pacnew"
	for _, tc := range []struct{ text, want string }{
		{"private UTF-8\n", "identical"}, {"# text\nprivate UTF-8\n", "comments"}, {"# private UTF-8\n", "locale"}, {"\x00", "unreadable"}, {strings.Repeat("x", configLimit+1), "unreadable"},
	} {
		write(next, tc.text)
		v, err := configRemnants(t.Context(), root)
		data, _ := json.Marshal(v)
		if err != nil || len(v.Changes) != 1 || v.Changes[0] != tc.want || strings.Contains(string(data), "private") {
			t.Fatal(string(data), err)
		}
	}
	write(filepath.Join(root, "other.pacnew"), "secret")
	if err := os.Symlink(path, filepath.Join(root, "other")); err != nil {
		t.Skip(err)
	}
	if configChange(filepath.Join(root, "other.pacnew")) != "unreadable" {
		t.Fatal("переход по ссылке")
	}
}
