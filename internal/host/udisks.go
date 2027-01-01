package host

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"time"

	"github.com/Hecatoncheir/doctor/internal/facts"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// HasUDisks проверяет наличие рабочего каталога службы без её запуска.
func HasUDisks() bool {
	info, err := os.Stat("/run/udisks2")
	return err == nil && info.IsDir()
}

const udisks = "org.freedesktop.UDisks2"

var driveObject = regexp.MustCompile("^/org/freedesktop/UDisks2/drives/[a-zA-Z0-9_]+$")
var namespace = regexp.MustCompile("^nvme[0-9]+n[0-9]+$")

// Не запускаем службу, не обновляем SMART и не просим polkit о повышении прав.
func diskBus(ctx context.Context, args ...string) ([]byte, error) {
	opts := []string{"--system", "--auto-start=no", "--allow-interactive-authorization=no", "--json=short"}
	cmd := exec.CommandContext(ctx, "busctl", append(opts, args...)...)
	cmd.WaitDelay = time.Second
	out := limitedOutput{max: 64 << 10}
	cmd.Stdout = &out
	err := cmd.Run()
	return out.buf.Bytes(), err
}

// Привязка через пространство имён не зависит от модели и порядка дисков.
func driveFor(ctx context.Context, controller string) string {
	paths, _ := filepath.Glob(filepath.Join(controllers, controller, controller+"n*"))
	for _, path := range paths {
		name := filepath.Base(path)
		if !namespace.MatchString(name) {
			continue
		}
		data, err := diskBus(ctx, "get-property", udisks, "/org/freedesktop/UDisks2/block_devices/"+name, udisks+".Block", "Drive")
		var obj struct{ Data string }
		if err == nil && json.Unmarshal(data, &obj) == nil && driveObject.MatchString(obj.Data) {
			return obj.Data
		}
	}
	return ""
}

func cachedSMART(ctx context.Context, d *facts.NVMe) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	path := driveFor(ctx, d.Controller)
	if path == "" {
		return
	}
	props, err := diskBus(ctx, "call", udisks, path, "org.freedesktop.DBus.Properties", "GetAll", "s", udisks+".NVMe.Controller")
	if err != nil {
		return
	}
	attrs, err := diskBus(ctx, "call", udisks, path, udisks+".NVMe.Controller", "SmartGetAttributes", "a{sv}", "0")
	if err != nil {
		return
	}
	useCachedSMART(d, props, attrs, time.Now())
}

func useCachedSMART(d *facts.NVMe, props, attrs []byte, now time.Time) {
	smart, age, err := parseCachedSMART(props, attrs, now)
	if err != nil {
		return
	}
	d.CacheAge = &age
	if age > 1800 {
		d.Error = "stale"
		return
	}
	d.SMART, d.Error = smart, ""
}

type busValue[T any] struct{ Data T }
type busReport[T any] struct{ Data []T }
type diskProperties struct {
	SmartUpdated         busValue[int64]
	SmartCriticalWarning busValue[[]string]
}
type udisksCounters struct {
	Spare       busValue[*uint8]  `json:"avail_spare"`
	Threshold   busValue[*uint8]  `json:"spare_thresh"`
	Used        busValue[*uint8]  `json:"percent_used"`
	MediaErrors busValue[*uint64] `json:"media_errors"`
}

func parseCachedSMART(properties, attributes []byte, now time.Time) (*p.SMART, int64, error) {
	var props busReport[diskProperties]
	var attrs busReport[udisksCounters]
	if json.Unmarshal(properties, &props) != nil || len(props.Data) != 1 || json.Unmarshal(attributes, &attrs) != nil || len(attrs.Data) != 1 {
		return nil, 0, fmt.Errorf("неверный ответ UDisks2")
	}
	when := props.Data[0].SmartUpdated.Data
	if when <= 0 || when > now.Unix() {
		return nil, 0, fmt.Errorf("неверное время SMART")
	}
	a := attrs.Data[0]
	smart := &p.SMART{Spare: a.Spare.Data, Threshold: a.Threshold.Data, Used: a.Used.Data}
	if a.MediaErrors.Data != nil {
		smart.MediaErrors = new(json.Number(fmt.Sprint(*a.MediaErrors.Data)))
	}
	if flags := props.Data[0].SmartCriticalWarning.Data; flags != nil {
		bits := map[string]uint8{"spare": 1, "temperature": 2, "degraded": 4, "readonly": 8, "volatile_mem": 16, "pmr_readonly": 32}
		smart.Warning = new(uint8)
		for _, flag := range flags {
			bit := bits[flag]
			if bit == 0 {
				bit = 128
			}
			*smart.Warning |= bit
		}
	}
	return smart, now.Unix() - when, nil
}
