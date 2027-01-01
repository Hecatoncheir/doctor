package systemcheck

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/sdk"
)

func TestControllerEvents(t *testing.T) {
	crc := `{"kind":"DualSense CRC (USB)","first":"1","last":"2","count":2,"boots_compared":3,"boots_seen":2}`
	bt := `{"kind":"bluetooth","first":"1","last":"2","count":1}`
	usb := `{"kind":"usb","first":"1","last":"2","count":2}`
	for _, tc := range []struct{ raw, want, part string }{
		{"null", "UNKNOWN", ""},
		{"[]", "PASS", ""},
		{"[" + usb + "]", "PASS", ""},
		{"[" + bt + "]", "INFO", "связь не установлена"},
		{"[" + crc + "," + bt + "]", "WARN", "предыдущих выборок с этой группой — 2"},
		{`[{"kind":"DualSense CRC","first":"1","last":"2","count":1,"boots_compared":0}]`, "WARN", "тип подключения неизвестен"},
	} {
		got := dualSense(sdk.Input{Facts: map[string]json.RawMessage{"system.kernel": []byte(tc.raw)}})
		if got.Status != tc.want || !strings.Contains(strings.Join(got.Details, " "), tc.part) {
			t.Error(tc, got)
		}
	}
}
