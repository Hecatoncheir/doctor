package host

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/facts"
)

type pciFailure struct{ Resource, Driver string }

const pciID = `([[:xdigit:]]{4}:[[:xdigit:]]{2}:[[:xdigit:]]{2}\.[0-7])`

var allocation = regexp.MustCompile(`^pci ` + pciID + `: (BAR [0-9]+|bridge window) \[[^]]+\]: (?:can't assign|failed to assign)`)
var failedProbe = regexp.MustCompile(`^[a-zA-Z0-9_-]+ ` + pciID + `: probe with driver ([a-zA-Z0-9_-]{1,48}) failed`)

func pciFailures(log string) map[string]pciFailure {
	failures := map[string]pciFailure{}
	for line := range strings.Lines(log) {
		if a := allocation.FindStringSubmatch(line); a != nil {
			f := failures[a[1]]
			if !slices.Contains(strings.Split(f.Resource, ", "), a[2]) {
				f.Resource = strings.TrimPrefix(f.Resource+", "+a[2], ", ")
			}
			failures[a[1]] = f
		}
		if a := failedProbe.FindStringSubmatch(line); a != nil {
			f := failures[a[1]]
			f.Driver = a[2]
			failures[a[1]] = f
		}
	}
	return failures
}

func pciReport(root string, failures map[string]pciFailure, journalErr error) ([]facts.Device, error) {
	links, err := pciLinks(root)
	if err != nil {
		return nil, err
	}
	if journalErr != nil {
		return append(links, facts.Device{State: "journal_missing"}), nil
	}
	var issues []facts.Device
	for addr, f := range failures {
		if f.Resource == "" {
			continue
		}
		path := filepath.Join(root, addr)
		d := facts.Device{Name: addr + " · " + f.Resource, State: "allocation"}
		if f.Driver != "" {
			d.Name += " · " + f.Driver
			d.State = "probe_failed"
		}
		if _, err := os.Stat(path); os.IsNotExist(err) {
			d.State = "removed"
		} else if driver, err := os.Readlink(filepath.Join(path, "driver")); err == nil && f.Resource != "bridge window" {
			d.State = "bound"
			d.Name += " · " + label(filepath.Base(driver))
		}
		issues = append(issues, d)
	}
	slices.SortFunc(issues, func(a, b facts.Device) int {
		rank := func(s string) int {
			switch s {
			case "probe_failed":
				return 0
			case "allocation":
				return 1
			default:
				return 2
			}
		}
		if diff := rank(a.State) - rank(b.State); diff != 0 {
			return diff
		}
		return strings.Compare(a.Name, b.Name)
	})
	return append(issues, links...), nil
}
