package host

import (
	"slices"
	"testing"
)

func TestWaylandModes(t *testing.T) {
	if got := activeModes("screen connected 1280x1024\n   1280x1024 0.00*"); !slices.Equal(got, []string{"screen · 1280x1024"}) {
		t.Fatal(got)
	}
	raw := `{"data":[1,[[["DP-1","Vendor","Model","serial-secret"],[["unused",800,600,60,1,[1],{}],["current",3440,1440,143.9998,1,[1],{"is-current":{"type":"b","data":true}}]],{}],[["DP-2"],[],{}]],[],{}]}`
	if got := mutterModes([]byte(raw)); !slices.Equal(got, []string{"DP-1 · 3440x1440 · 144.00 Hz"}) {
		t.Fatal(got)
	}
	for _, bad := range []string{"", "null", `{"data":[1,[[[]]]]}`} {
		if len(mutterModes([]byte(bad))) != 0 {
			t.Fatal(bad)
		}
	}
	got := wlrootsModes("DP-1 monitor secret\n  Modes:\n    1024x768 px, 60.000000 Hz (preferred)\n    1920x1080 px, 59.940 Hz (current)\n")
	if !slices.Equal(got, []string{"DP-1 · 1920x1080 · 59.940 Hz"}) {
		t.Fatal(got)
	}
}
