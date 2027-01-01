package host

import (
	"slices"
	"testing"
)

func TestDIMMPaths(t *testing.T) {
	const base = "/sys/firmware/dmi/entries/"
	got := dimmCommands([]string{base + "17-0/raw", base + "17-a/raw", base + "17-2/../17-9/raw", "/tmp/17-1/raw", base + "17-2/rawx", base + "17-9;echo/raw"})
	if len(got) != 1 || !slices.Equal(got[0], []string{"/usr/bin/sudo", "-n", "--", "/usr/bin/head", "-c", "96", "--", base + "17-0/raw"}) {
		t.Fatal(got)
	}
}
