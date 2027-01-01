package host

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDevicePrivacy(t *testing.T) {
	raw := `{"data":[{"/path_secret":{"org.bluez.Adapter1":{"Powered":{"data":true}},"org.bluez.Device1":{"Name":{"data":"secret"},"Connected":{"data":true}},"org.bluez.Battery1":{"Percentage":{"data":64}}}}]}`
	bt, err := bluezDevices([]byte(raw))
	if err != nil || len(bt) != 2 || bt[1].Values["capacity"] != 64 {
		t.Fatal(bt, err)
	}
	fw, err := firmwareDevices([]byte(`{"data":[[{"Name":{"data":"UEFI"},"Serial":{"data":"secret"},"Version":{"data":"2"}}]]}`))
	if err != nil || len(fw) != 1 || fw[0].State != "2" {
		t.Fatal(fw, err)
	}
	sound, err := audioNodes([]byte(`[{"type":"PipeWire:Interface:Node","info":{"state":"error","props":{"application.name":"secret","media.class":"Audio/Sink"}}}]`))
	if err != nil || len(sound) != 1 || sound[0].State != "error" {
		t.Fatal(sound, err)
	}
	data, _ := json.Marshal([]any{bt, fw, sound})
	if strings.Contains(string(data), "secret") {
		t.Fatal(string(data))
	}
	if _, err = audioNodes(nil); err == nil {
		t.Fatal("нет PipeWire")
	}
	if _, err = firmwareDevices(nil); err == nil {
		t.Fatal("нет fwupd")
	}
	if _, err = bluezDevices(nil); err == nil {
		t.Fatal("нет BlueZ")
	}
}

func TestDeviceSysfs(t *testing.T) {
	root := t.TempDir()
	write := func(key, v string) {
		t.Helper()
		path := filepath.Join(root, key)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(v), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("hwmon0/fan1_input", "1234")
	write("hwmon0/fan1_alarm", "1")
	write("cooling_device1/max_state", "5")
	write("cooling_device1/cur_state", "2")
	write("1-1.1/speed", "480")
	write("1-1.1:1.0/speed", "480")
	write("BAT0/type", "Battery")
	write("BAT0/energy_full", "1000")
	write("device_secret/type", "Battery")
	write("device_secret/scope", "Device")
	write("device_secret/capacity", "75")
	write("0000:01:00.0/current_link_speed", "8.0 GT/s PCIe")
	write("0000:01:00.0/current_link_width", "4")
	write("board_name", "Mainboard")
	write("board_serial", "secret")
	f, err := fans(root)
	if err != nil || len(f) != 1 || f[0].Values["input"] != 1234 || f[0].Values["alarm"] != 1 {
		t.Fatal(f, err)
	}
	c, err := cooling(root)
	if err != nil || len(c) != 1 || c[0].Values["cur_state"] != 2 {
		t.Fatal(c, err)
	}
	u, err := usbDevices(root)
	if err != nil || len(u) != 1 || u[0].Values["speed"] != 480 {
		t.Fatal(u, err)
	}
	b, err := batteries(root, false)
	if err != nil || len(b) != 1 || b[0].Values["energy_full"] != 1000 {
		t.Fatal(b, err)
	}
	d, err := batteries(root, true)
	if err != nil || len(d) != 1 || d[0].Values["capacity"] != 75 || strings.Contains(d[0].Name, "secret") {
		t.Fatal(d, err)
	}
	l, err := pciLinks(root)
	if err != nil || len(l) != 1 || l[0].Values["current_link_width"] != 4 {
		t.Fatal(l, err)
	}
	m, err := board(root, root+"/efi")
	if err != nil || len(m) != 1 || m[0].State != "Mainboard" {
		t.Fatal(m, err)
	}
}

func TestDeviceEvents(t *testing.T) {
	data := `{"__REALTIME_TIMESTAMP":"1000000","_TRANSPORT":"kernel","MESSAGE":"usb 1-1.2: USB disconnect, device number 5"}
{"__REALTIME_TIMESTAMP":"1000001","SYSLOG_IDENTIFIER":"pipewire","MESSAGE":"xrun audio"}
{"__REALTIME_TIMESTAMP":"1000002","SYSLOG_IDENTIFIER":"other","MESSAGE":"xrun video"}`
	groups, err := parseJournal([]byte(data), nil)
	if err != nil || len(groups["audio.errors"]) != 1 || groups["audio.errors"][0].Count != 1 || len(groups["hardware.usb.events"]) != 1 || groups["hardware.usb.events"][0].Kind != "1-1.2" {
		t.Fatal(groups, err)
	}
}
