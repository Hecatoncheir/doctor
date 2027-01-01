package main

import "testing"

func TestPeripheralWASM(t *testing.T) {
	check := factCheck(t)
	for _, id := range []string{"hardware.fans", "hardware.cooling", "hardware.pcie", "hardware.board", "hardware.usb", "hardware.bluetooth", "hardware.firmware", "power.battery", "power.peripherals", "power.profile", "audio.pipewire"} {
		check(id, "", "UNKNOWN")
		check(id, "[]", "SKIP")
	}
	check("hardware.fans", `[{"name":"fan","values":{"input":0}}]`, "INFO")
	check("hardware.fans", `[{"name":"fan","values":{"input":0,"alarm":1}}]`, "WARN")
	check("hardware.cooling", `[{"name":"cpu","values":{"cur_state":1,"max_state":5}}]`, "INFO")
	check("hardware.usb", `[{"name":"port","values":{"speed":480}}]`, "INFO")
	check("hardware.pcie", `[{"name":"pci","state":"16 GT/s","values":{"current_link_width":4}}]`, "INFO")
	check("hardware.bluetooth", `[{"name":"BT1","state":"connected","values":{"capacity":65}}]`, "INFO")
	check("hardware.board", `[{"name":"board","state":"Motherboard"}]`, "INFO")
	check("hardware.firmware", `[{"name":"UEFI","state":"2.00"}]`, "INFO")
	check("power.profile", `[{"name":"ACPI","state":"balanced"}]`, "INFO")
	check("power.battery", `[{"name":"BAT1","values":{"charge_full":2000000,"charge_full_design":4000000,"cycle_count":800}}]`, "WARN")
	check("power.peripherals", `[{"name":"BAT1","values":{"capacity":20}}]`, "INFO")
	check("audio.pipewire", `[{"name":"pipewire","state":"active"}]`, "INFO")
	check("audio.pipewire", `[{"name":"Audio/Sink","state":"error"}]`, "WARN")
	for _, id := range []string{"hardware.usb.events", "audio.errors"} {
		check(id, "", "UNKNOWN")
		check(id, "[]", "PASS")
		check(id, `[{"kind":"event","count":3,"first":"2027-01-01T00:00:00Z","last":"2027-01-01T00:00:01Z"}]`, "WARN")
	}
}
