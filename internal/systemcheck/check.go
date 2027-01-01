// Package systemcheck содержит общие правила официальных WASM-проверок Linux.
package systemcheck

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/sdk"
)

func Register(id, name, en string) {
	words := map[string]string{
		"name": en, "missing": "Source unavailable", "events": "Events in the last 5000 journal entries this boot",
		"units": "Units", "failed": "Failed", "synced": "System clock synchronized", "unsynced": "Clock synchronization not confirmed",
		"checked": "Checked", "skipped": "Unavailable", "zombies": "Zombies", "deleted": "Processes using deleted libraries",
		"files": "File handles", "threads": "Threads", "boot": "From kernel start", "userspace": "Userspace", "slow": "Longest service activation", "sec": "s",
	}
	check := sdk.Check{
		ID: id, Name: name, Version: "1.0.0", Category: "system", Platforms: []string{"linux"}, Profiles: []string{"system"},
		Requires: []string{id}, Execution: &sdk.Execution{Cost: "periodic"},
		Translations: sdk.Translations{"en": words}, Run: func(in sdk.Input) sdk.Result { return evaluate(in, id) },
	}
	if id == "system.boot.slow" {
		check.Version = "1.1.0"
		words["wait.yes"] = "Network wait is on the reported critical chain"
		words["wait.no"] = "Network wait is outside the reported critical chain"
		words["wait.unknown"] = "The critical chain could not be determined"
		words["wait.advice"] = "Service duration does not measure time saved by disabling it. Inspect dependencies"
	}
	if id == "system.restart" {
		check.Version = "1.1.0"
	}
	if id == "hardware.dualsense" {
		check.Category = "hardware"
		check.Profiles = []string{"hardware", "gaming"}
		check.Requires = []string{"system.kernel"}
		words["compare"] = "Compare USB and Bluetooth under the same conditions. A CRC error alone does not establish a wireless fault."
		words["context"] = "Other Bluetooth errors in the same log (no confirmed link): {0}"
		words["transport"] = "DualSense CRC (unknown transport)"
	}
	if id == "system.kernel" || id == "hardware.dualsense" {
		if id == "system.kernel" {
			check.Version = "1.2.0"
		}
		words["alerts"] = "Kernel events requiring attention"
		words["tdx.amd"] = "Intel TDX unavailable on AMD (informational)"
		words["boots"] = "Previous boots sampled: {0}/3"
		words["seen"] = "also seen in {0} previous samples"
		words["new"] = "new in the available samples"
		words["limited"] = "samples at the 5000 entry limit: {0}"
		words["nohistory"] = "Previous boot logs unavailable"
	}
	if id == "system.journal" {
		check.Version = "1.1.0"
		words["recovered"] = "recovered"
		words["user.recovered"] = "User service started on retry"
		words["system.recovered"] = "System service started on retry"
		words["keyring.recovered"] = "Login keyring unlocked after initial failure"
		words["user.failed"] = "User service start failed"
		words["system.failed"] = "System service start failed"
		words["keyring.failed"] = "Login keyring unavailable"
		words["a2dp.failed"] = "Bluetooth audio connection failed (A2DP)"
		words["steam.failed"] = "Steam client unavailable at the time of the request"
		check.Platforms = []string{"linux", "windows", "darwin"}
		words["windows.events"] = "Errors in up to 5000 recent System events"
		words["darwin.events"] = "Errors and faults in the last two minutes"
	}
	if id != "system.boot" && id != "system.boot.slow" {
		check.Monitoring = &sdk.Monitoring{Supported: true, Interval: 300}
	}
	sdk.Register(check)
}

func missing(in sdk.Input) sdk.Result {
	return sdk.Unknown(in.Text("missing", "Источник недоступен"))
}

func evaluate(in sdk.Input, id string) sdk.Result {
	switch id {
	case "hardware.dualsense":
		return dualSense(in)
	case "system.kernel", "system.journal", "system.coredumps", "system.watchdog":
		return Events(in, id)
	case "system.services.user", "system.timers":
		return units(in, id)
	case "system.restart", "system.zombies":
		return processes(in, id)
	case "system.limits":
		return limits(in, id)
	case "system.boot":
		return boot(in, id)
	case "system.boot.slow":
		return slow(in, id)
	case "system.time":
		v, err := sdk.Fact[*bool](in, id)
		if err != nil || v == nil {
			return missing(in)
		}
		if !*v {
			return sdk.Warn(in.Text("unsynced", "Синхронизация часов не подтверждена"))
		}
		return sdk.Pass(in.Text("synced", "Системные часы синхронизированы"))
	}
	return missing(in)
}

func counted(label string, n int) sdk.Result {
	r := sdk.Pass(fmt.Sprintf("%s · %d", label, n))
	if n > 0 {
		r.Status = "WARN"
	}
	return r
}

func Events(in sdk.Input, id string) sdk.Result {
	v, err := sdk.Fact[[]facts.EventGroup](in, id)
	if err != nil || v == nil {
		return missing(in)
	}
	return eventReport(in, id, v)
}

func eventReport(in sdk.Input, id string, v []facts.EventGroup) sdk.Result {
	total, notices := 0, 0
	var details []string
	for _, g := range v {
		if g.Count < 1 || g.First == "" || g.Last < g.First {
			return missing(in)
		}
		total += g.Count
		kind := g.Kind
		if id == "system.journal" {
			if label, ok := journalLabels[kind]; ok {
				if label.recovered {
					notices += g.Count
				}
				kind = in.Text(kind, label.title)
			}
		}
		if id == "system.kernel" && kind == "virt/tdx: unsupported" && g.CPUVendor == "AuthenticAMD" {
			notices += g.Count
			kind = in.Text("tdx.amd", "Intel TDX недоступна на AMD (для справки)")
		}
		line := fmt.Sprintf("%s × %d · %s — %s", kind, g.Count, g.First, g.Last)
		if g.Compared != nil && *g.Compared > 0 {
			if g.Seen > 0 {
				line += " · " + in.Text("seen", "повторяется, предыдущих выборок с этой группой — {0}", fmt.Sprint(g.Seen))
			} else {
				line += " · " + in.Text("new", "новая группа в доступных выборках")
			}
		}
		details = append(details, line)
	}
	label := in.Text("events", "События в последних 5000 записях текущей загрузки")
	switch in.OS {
	case "windows":
		label = in.Text("windows.events", "Ошибки среди последних 5000 событий System")
	case "darwin":
		label = in.Text("darwin.events", "Ошибки и сбои за последние две минуты")
	}
	r := counted(label, total)
	if id == "system.journal" && notices > 0 {
		r.Message += fmt.Sprintf(" · %s %d", in.Text("recovered", "восстановлено"), notices)
		if notices == total {
			r.Status = "INFO"
		}
	}
	if id == "system.kernel" && total > 0 {
		r.Metrics = kernelMetrics(in, v, total-notices)
		if notices == total {
			r.Status = "INFO"
		}
	}
	if id == "hardware.usb.events" && total > 0 {
		r.Status = "INFO"
		for _, event := range v {
			if event.Count >= 3 {
				r.Status = "WARN"
			}
		}
	}
	if len(v) > 0 && v[0].Compared != nil {
		g := v[0]
		info := in.Text("boots", "Проверено предыдущих загрузок · {0}/3", fmt.Sprint(*g.Compared))
		if *g.Compared == 0 {
			info = in.Text("nohistory", "Журналы предыдущих загрузок недоступны")
		}
		if g.Limited > 0 {
			info += " · " + in.Text("limited", "выборок с лимитом 5000 записей · {0}", fmt.Sprint(g.Limited))
		}
		details = append([]string{info}, details...)
	}
	r.Details = details[:min(60, len(details))]
	return r
}

func units(in sdk.Input, id string) sdk.Result {
	v, err := sdk.Fact[facts.UnitState](in, id)
	if err != nil || v.Failed == nil || v.Total < len(v.Failed) {
		return missing(in)
	}
	r := counted(in.Text("failed", "С ошибкой"), len(v.Failed))
	r.Message += fmt.Sprintf(" · %s %d", in.Text("units", "Всего"), v.Total)
	r.Details = v.Failed[:min(40, len(v.Failed))]
	return r
}

func processes(in sdk.Input, id string) sdk.Result {
	v, err := sdk.Fact[facts.ProcessState](in, id)
	if err != nil || v.Checked <= 0 || v.Count < 0 || v.Count > v.Checked {
		return missing(in)
	}
	label := in.Text("zombies", "Зомби")
	if id == "system.restart" {
		label = in.Text("deleted", "Процессы с удалёнными библиотеками")
	}
	r := counted(label, v.Count)
	r.Message += fmt.Sprintf(" · %s %d", in.Text("checked", "Проверено"), v.Checked)
	if v.Skipped > 0 {
		r.Message += fmt.Sprintf(" · %s %d", in.Text("skipped", "Недоступно"), v.Skipped)
		if v.Count == 0 {
			r.Status = "UNKNOWN"
		}
	}
	if id == "system.restart" && len(v.Mappings) > 0 {
		for _, m := range v.Mappings {
			name := strings.TrimSpace(fmt.Sprintf("PID %d %s", m.PID, m.Name))
			r.Details = append(r.Details, name+" · "+strings.Join(m.Libraries, ", "))
		}
		return r
	}
	var ids []string
	for _, pid := range v.PIDs {
		ids = append(ids, strconv.Itoa(pid))
	}
	if len(ids) > 0 {
		r.Details = []string{"PID · " + strings.Join(ids, ", ")}
	}
	return r
}

func limits(in sdk.Input, id string) sdk.Result {
	v, err := sdk.Fact[facts.Limits](in, id)
	if err != nil || v.Files.Max == 0 || v.Threads.Max == 0 {
		return missing(in)
	}
	r := sdk.Pass("")
	var parts []string
	for i, l := range []facts.Limit{v.Files, v.Threads} {
		label := []string{in.Text("files", "Файловые дескрипторы"), in.Text("threads", "Потоки")}[i]
		ratio := float64(l.Used) * 100 / float64(l.Max)
		if ratio >= 90 {
			r.Status = "WARN"
		}
		parts = append(parts, fmt.Sprintf("%s %.1f %%", label, ratio))
		r.Details = append(r.Details, fmt.Sprintf("%s · %d / %d", label, l.Used, l.Max))
		r.Metrics = append(r.Metrics, sdk.Metric{Key: []string{"files", "threads"}[i], Label: label, Value: ratio, Unit: "%", Kind: "gauge"})
	}
	r.Message = strings.Join(parts, " · ")
	return r
}

func boot(in sdk.Input, id string) sdk.Result {
	v, err := sdk.Fact[facts.Boot](in, id)
	if err != nil || v.Total <= 0 || v.Userspace < 0 || v.Userspace > v.Total {
		return missing(in)
	}
	sec := in.Text("sec", "с")
	label := in.Text("boot", "От запуска ядра")
	r := sdk.Info(fmt.Sprintf("%s %.2f %s · %s %.2f %s", label, v.Total, sec, in.Text("userspace", "Пользовательская среда"), v.Userspace, sec))
	r.Metrics = []sdk.Metric{{Key: "boot.seconds", Label: label, Value: v.Total, Unit: "s", Kind: "gauge"}}
	return r
}

func slow(in sdk.Input, id string) sdk.Result {
	v, err := sdk.Fact[[]facts.StartupUnit](in, id)
	if err != nil || len(v) == 0 {
		return missing(in)
	}
	r := sdk.Info("")
	for _, u := range v {
		if u.Name == "" || u.Seconds < 0 {
			return missing(in)
		}
		r.Details = append(r.Details, fmt.Sprintf("%s · %.3f %s", u.Name, u.Seconds, in.Text("sec", "с")))
	}
	for _, u := range v {
		if u.Name == "NetworkManager-wait-online.service" {
			r.Details = append(r.Details, waitAdvice(in, u)...)
			break
		}
	}
	r.Message = in.Text("slow", "Дольше всего запускалась служба") + " · " + r.Details[0]
	if v[0].Seconds >= 30 {
		r.Status = "WARN"
	}
	return r
}

var journalLabels = map[string]struct {
	title     string
	recovered bool
}{
	"user.recovered":    {"Пользовательская служба запущена повторно", true},
	"system.recovered":  {"Системная служба запущена повторно", true},
	"keyring.recovered": {"Связка ключей разблокирована после начальной ошибки", true},
	"user.failed":       {"Ошибка запуска пользовательской службы", false},
	"system.failed":     {"Ошибка запуска системной службы", false},
	"keyring.failed":    {"Связка ключей недоступна", false},
	"a2dp.failed":       {"Ошибка подключения звука Bluetooth (A2DP)", false},
	"steam.failed":      {"Клиент Steam был недоступен в момент запроса", false},
}

func waitAdvice(in sdk.Input, u facts.StartupUnit) []string {
	msg := in.Text("wait.unknown", "Критическую цепочку загрузки определить не удалось")
	if u.Critical != nil {
		if *u.Critical {
			msg = in.Text("wait.yes", "Ожидание сети входит в показанную критическую цепочку загрузки")
		} else {
			msg = in.Text("wait.no", "Ожидание сети вне показанной критической цепочки загрузки")
		}
	}
	return []string{msg, in.Text("wait.advice", "Длительность запуска службы не равна возможной экономии времени. Проверьте зависимости") + " · systemctl list-dependencies --reverse network-online.target"}
}
