package host

import (
	"context"
	"regexp"
	"strings"
	"sync"

	"github.com/Hecatoncheir/doctor/internal/facts"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// Модули получают только сводные счётчики из одной выборки, без строк журнала.
type kernelEvents struct {
	comparison sync.Once
	compared   []facts.EventGroup
	groups     eventGroups
	pci        map[string]pciFailure
	err        error
	oom        *int
	graphics   *p.GraphicsEvents
	storage    map[string]int
}

func readEvents(ctx context.Context) *kernelEvents {
	var messages strings.Builder
	groups, err := readSystemEvents(ctx, &messages)
	if err != nil {
		return &kernelEvents{err: err}
	}
	log := messages.String()
	return &kernelEvents{groups: groups, pci: pciFailures(log), oom: new(oomMessages(log)), graphics: parseGraphicsEvents(log), storage: storageErrors(log)}
}

var diskPatterns = []struct {
	key string
	re  *regexp.Regexp
}{
	{"filesystem", regexp.MustCompile(`(ext[234]-fs (error|warning)|xfs \([^)]+\): .*(corrupt|i/o error|shut down)|btrfs (error|critical)|f2fs-fs .*corrupt|remounting filesystem read-only)`)},
	{"io", regexp.MustCompile(`(i/o error,? (on )?(dev|device) |blk_update_request: .*error|critical medium error|uncorrectable error .*dev )`)},
	{"nvme", regexp.MustCompile(`nvme[0-9]+: .*(i/o .*timeout|controller is down|controller not ready|resetting controller|device not ready)`)},
	{"ata", regexp.MustCompile(`ata[0-9]+(\.[0-9]+)?: (failed command:|hard resetting link|exception emask|error:)`)},
}

func storageErrors(log string) map[string]int {
	out := map[string]int{}
	for line := range strings.Lines(log) {
		text := strings.ToLower(line)
		for _, p := range diskPatterns {
			if p.re.MatchString(text) {
				out[p.key]++
				break
			}
		}
	}
	return out
}

func oomMessages(log string) int {
	n := 0
	for line := range strings.Lines(log) {
		text := strings.ToLower(line)
		if strings.Contains(text, "out of memory: killed process ") || strings.Contains(text, "out of memory: kill process ") {
			n++
		}
	}
	return n
}
