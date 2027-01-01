package host

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

var slotName = regexp.MustCompile("^17-[0-9]+$")

// Пути и команды формируются хостом без данных из манифеста или пользовательского ввода.
type DIMMPlan struct{ commands [][]string }

func (p DIMMPlan) Commands() []string {
	var lines []string
	for _, cmd := range p.commands {
		lines = append(lines, strings.Join(cmd, " "))
	}
	return lines
}

func PlanDIMMs() DIMMPlan {
	paths, _ := filepath.Glob("/sys/firmware/dmi/entries/17-*/raw")
	return DIMMPlan{dimmCommands(paths)}
}

func dimmCommands(paths []string) [][]string {
	var commands [][]string
	for _, path := range paths {
		slot := filepath.Base(filepath.Dir(path))
		if slotName.MatchString(slot) && path == "/sys/firmware/dmi/entries/"+slot+"/raw" {
			commands = append(commands, []string{"/usr/bin/sudo", "-n", "--", "/usr/bin/head", "-c", "96", "--", path})
		}
	}
	return commands
}

func (plan DIMMPlan) Read(ctx context.Context) ([]p.DIMM, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var out []p.DIMM
	for _, cmd := range plan.commands {
		path := cmd[len(cmd)-1]
		proc := exec.CommandContext(ctx, cmd[0], cmd[1:]...)
		proc.Env = []string{"PATH=/usr/bin", "LC_ALL=C"}
		proc.WaitDelay = time.Second
		raw, err := proc.Output()
		if err != nil {
			return nil, fmt.Errorf("SMBIOS %s: %w", path, err)
		}
		if d, ok := parseDIMM(raw); ok {
			d.Slot = filepath.Base(filepath.Dir(path))
			out = append(out, d)
		}
	}
	return out, nil
}
