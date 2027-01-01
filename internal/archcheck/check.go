package archcheck

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/sdk"
)

func Register(id, name, en string) {
	words := map[string]string{
		"name": en, "noyay": "yay is not installed", "unavailable": "Source unavailable", "running": "Running kernel", "installed": "Installed modules",
		"reboot": "No modules for the running kernel. Check whether a reboot is needed", "match": "Modules match the running kernel",
		"images": "Standard initramfs images", "missing": "Missing or empty", "old": "Older than the kernel",
		"partial": "Inaccessible directories", "cache": "Old archives", "age": "Age in days",
		"mirrors": "Matched mirrors", "delay": "Mean delay in seconds", "rate": "Completion",
		"unknown": "No data", "tool": "Collect data for this check", "unit": "MiB",
	}
	policy := &sdk.Execution{Cost: "periodic"}
	c := sdk.Check{ID: id, Name: name, Version: "1.0.0", Category: "arch", Platforms: []string{"arch"}, Profiles: []string{"arch"},
		Execution: policy, Requires: []string{id}, Translations: sdk.Translations{"en": words}, Run: func(in sdk.Input) sdk.Result { return evaluate(in, id, name) }}
	switch id {
	case "arch.pacnew":
		c.Version = "1.1.0"
		words["identical"] = "Identical files"
		words["comments"] = "Only blank lines or # comments differ"
		words["locale"] = "Keep the enabled locales when merging"
		words["changed"] = "Active lines differ. Review and merge manually"
		words["unreadable"] = "Comparison unavailable"
	case "arch.integrity", "arch.rebuild":
		policy.Cost = "heavy"
	case "arch.aur", "arch.updates", "arch.mirrors":
		policy.Network = true
	}
	tools := map[string][2]string{
		"arch.dkms":  {"dkms", "dkms"},
		"arch.cache": {"paccache", "pacman-contrib"}, "arch.updates": {"checkupdates", "pacman-contrib"},
		"arch.rebuild": {"checkrebuild", "rebuild-detector"},
	}
	if tool, ok := tools[id]; ok {
		c.Tools = []sdk.Tool{{Binary: tool[0], Description: "Получить данные для проверки", Packages: map[string]string{"arch": tool[1]}}}
		words["tool."+tool[0]] = words["tool"]
	}
	if id == "arch.updates" {
		c.Tools = append(c.Tools, sdk.Tool{Binary: "fakeroot", Description: "Обновить временную базу checkupdates", Packages: map[string]string{"arch": "fakeroot"}})
		words["tool.fakeroot"] = "Refresh the temporary checkupdates database"
	}
	sdk.Register(c)
}

func unavailable(in sdk.Input) sdk.Result {
	return sdk.Unknown(in.Text("unavailable", "Источник недоступен"))
}

func evaluate(in sdk.Input, id, name string) sdk.Result {
	switch id {
	case "arch.kernel", "arch.reboot":
		return kernel(in, id)
	case "arch.initramfs":
		return initramfs(in, id)
	case "arch.mirrors":
		return mirrors(in, id)
	case "arch.cache":
		v, err := sdk.Fact[*facts.ArchCache](in, id)
		if err != nil || v == nil || v.Archives < 0 || v.Bytes < 0 {
			return unavailable(in)
		}
		return sdk.Info(fmt.Sprintf("%s · %d · %.2f %s", in.Text("cache", "Устаревшие архивы"), v.Archives, float64(v.Bytes)/(1<<20), in.Text("unit", "МиБ")))
	case "arch.keyring":
		v, err := sdk.Fact[facts.Keyring](in, id)
		if err != nil || v.Version == "" || v.Age < 0 {
			return unavailable(in)
		}
		r := sdk.Info(fmt.Sprintf("archlinux-keyring %s · %s %d", v.Version, in.Text("age", "Возраст в днях"), v.Age))
		if v.Age > 120 {
			r.Status = "WARN"
		}
		return r
	}
	return list(in, id, name)
}

func kernel(in sdk.Input, id string) sdk.Result {
	v, err := sdk.Fact[facts.Kernel](in, id)
	if err != nil || v.Running == "" || len(v.Installed) == 0 {
		return unavailable(in)
	}
	current := in.Text("running", "Активное ядро") + " · " + v.Running
	installed := in.Text("installed", "Установленные модули") + " · " + strings.Join(v.Installed, ", ")
	r := sdk.Info(current)
	r.Details = []string{installed}
	if id == "arch.reboot" {
		r = sdk.Pass(in.Text("match", "Есть модули для активного ядра"))
		if !slices.Contains(v.Installed, v.Running) {
			r = sdk.Warn(in.Text("reboot", "Нет модулей активного ядра. Проверьте необходимость перезагрузки"))
		}
		r.Details = []string{current, installed}
	}
	return r
}

func initramfs(in sdk.Input, id string) sdk.Result {
	v, err := sdk.Fact[[]facts.Initramfs](in, id)
	if err != nil || len(v) == 0 {
		return unavailable(in)
	}
	r := sdk.Pass(fmt.Sprintf("%s · %d", in.Text("images", "Стандартные образы initramfs"), len(v)))
	for _, image := range v {
		text := image.Name
		switch {
		case !image.Image:
			r.Status = "WARN"
			text += " · " + in.Text("missing", "Нет файла или файл пуст")
		case image.Older:
			r.Status = "WARN"
			text += " · " + in.Text("old", "Образ старше ядра")
		}
		r.Details = append(r.Details, text)
	}
	return r
}

func mirrors(in sdk.Input, id string) sdk.Result {
	v, err := sdk.Fact[[]facts.Mirror](in, id)
	if err != nil || len(v) == 0 {
		return unavailable(in)
	}
	r := sdk.Pass(fmt.Sprintf("%s · %d", in.Text("mirrors", "Зеркала с данными Arch"), len(v)))
	for _, m := range v {
		delay := in.Text("unknown", "Нет данных")
		if m.Delay != nil {
			delay = fmt.Sprint(*m.Delay)
		} else if r.Status == "PASS" {
			r.Status = "UNKNOWN"
		}
		if !m.Active || m.Completion < 0.95 || (m.Delay != nil && *m.Delay > 3600) {
			r.Status = "WARN"
		}
		r.Details = append(r.Details, fmt.Sprintf("№%d · %s %s · %s %.1f %%", m.Position, in.Text("delay", "Средняя задержка, с"), delay, in.Text("rate", "Успешные запросы"), m.Completion*100))
	}
	return r
}

func list(in sdk.Input, id, name string) sdk.Result {
	if id == "arch.aur" && string(in.Facts[id]) == "null" {
		return sdk.Skip(in.Text("noyay", "yay не установлен"))
	}
	v, err := sdk.Fact[facts.ArchList](in, id)
	if err != nil || v.Items == nil || v.Total < len(v.Items) || v.Total > 0 && len(v.Items) == 0 {
		return unavailable(in)
	}
	r := sdk.Pass(fmt.Sprintf("%s · %d", in.Text("name", name), v.Total))
	r.Details = v.Items
	if id == "arch.pacnew" {
		descriptions := map[string]string{"identical": "Файлы совпадают", "comments": "Различаются только пустые строки или строки с #", "locale": "При слиянии сохраните включённые локали", "changed": "Различаются активные строки. Сверьте и объедините вручную", "unreadable": "Сравнение недоступно"}
		for i, key := range v.Changes {
			if i < len(r.Details) && descriptions[key] != "" {
				r.Details[i] += " · " + in.Text(key, descriptions[key])
			}
		}
	}
	switch id {
	case "arch.dkms":
		if v.Total > len(v.Items) {
			r.Status = "UNKNOWN"
		}
		for _, item := range v.Items {
			if !strings.HasSuffix(item, ": installed") {
				r.Status = "WARN"
			}
		}
	case "arch.foreign", "arch.ignored", "arch.orphans", "arch.aur", "arch.updates":
		r.Status = "INFO"
	default:
		if v.Total > 0 {
			r.Status = "WARN"
		}
	}
	if v.Skipped > 0 {
		r.Message += fmt.Sprintf(" · %s %d", in.Text("partial", "Недоступные каталоги"), v.Skipped)
		if v.Total == 0 {
			r.Status = "UNKNOWN"
		}
	}
	return r
}
