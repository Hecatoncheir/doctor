package host

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"time"

	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

var ataName = regexp.MustCompile("^sd[a-z]+$")
var ataBus = regexp.MustCompile("/ata[0-9]+/")

// Только непосредственные ATA-устройства. Автоопределение USB-мостов может разбудить диск.
func ataDevices(root string) []string {
	var result []string
	paths, _ := filepath.Glob(filepath.Join(root, "sd*"))
	for _, path := range paths {
		link, err := filepath.EvalSymlinks(path)
		if err == nil && ataName.MatchString(filepath.Base(path)) && ataBus.MatchString(link) && sysValue(path, "device/type") == "0" {
			result = append(result, path)
		}
	}
	return result
}

func ataHealth(ctx context.Context) []p.ATAHealth {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out := []p.ATAHealth{}
	for _, path := range ataDevices("/sys/block") {
		v := p.ATAHealth{Device: filepath.Base(path), Model: sysValue(path, "device/model")}
		if rota := sysValue(path, "queue/rotational"); rota == "0" || rota == "1" {
			v.Rotational = new(rota == "1")
		}
		readATA(ctx, &v)
		out = append(out, v)
	}
	return out
}

func readATA(ctx context.Context, v *p.ATAHealth) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "smartctl", "-j", "-q", "noserial", "-d", "ata", "-n", "standby,3,5", "-H", "-A", "/dev/"+v.Device)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	cmd.WaitDelay = time.Second
	data, err := cmd.Output()
	if ctx.Err() != nil {
		v.Error = "timeout"
		return
	}
	var exit *exec.ExitError
	switch {
	case errors.Is(err, exec.ErrNotFound):
		v.Error = "missing_tool"
	case errors.Is(err, os.ErrPermission) || denied(string(data)):
		v.Error = "permission"
	case err == nil:
		decodeATA(v, data, 0)
	case errors.As(err, &exit) && denied(string(exit.Stderr)):
		v.Error = "permission"
	case exit != nil && exit.ExitCode() > 0:
		decodeATA(v, data, exit.ExitCode())
	default:
		v.Error = "unavailable"
	}
}

func decodeATA(v *p.ATAHealth, data []byte, code int) {
	v.ExitCode = code
	switch code {
	case 3:
		v.Error = "standby"
		return
	case 5:
		v.Error = "power_unknown"
		return
	}
	if code&3 != 0 {
		v.Error = "unavailable"
		return
	}
	var report struct {
		Status struct {
			Passed *bool `json:"passed"`
		} `json:"smart_status"`
		Temperature struct {
			Current *int `json:"current"`
		} `json:"temperature"`
		Attributes struct {
			Table []struct {
				ID  int `json:"id"`
				Raw struct {
					Value *uint64 `json:"value"`
				} `json:"raw"`
			} `json:"table"`
		} `json:"ata_smart_attributes"`
	}
	if json.Unmarshal(data, &report) != nil {
		v.Error = "invalid"
		return
	}
	v.Passed = report.Status.Passed
	v.Temperature = report.Temperature.Current
	for _, a := range report.Attributes.Table {
		switch a.ID {
		case 5:
			v.Reallocated = a.Raw.Value
		case 197:
			v.Pending = a.Raw.Value
		case 198:
			v.Uncorrectable = a.Raw.Value
		case 199:
			v.CRC = a.Raw.Value
		}
	}
}
