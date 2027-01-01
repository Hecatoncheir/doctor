package maintenance

import "testing"

func TestPortableManagers(t *testing.T) {
	for manager, out := range map[string]string{
		"apt":    "SUMMARY\nInst apt [3] (4 Debian)\nConf apt",
		"dnf":    "dnf5.x86_64   5.3   updates",
		"winget": "Name Id Version Available\n-------------------\nApp Microsoft.AppInstaller 1 2\n1 upgrades available.",
	} {
		got := portableUpdates(manager, out)
		if len(got) != 1 || !managerPending(manager, got) {
			t.Fatal(manager, got)
		}
	}
}
