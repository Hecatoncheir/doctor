package securitycheck

import (
	"fmt"
	"strings"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/sdk"
)

func Register(id, name, en string) {
	words := map[string]string{
		"name": en, "unknown": "Data unavailable", "empty": "No applicable source or configuration detected", "audit": "Packages reported by arch-audit",
		"inactive": "No active service among those checked", "services": "Service status does not establish the filtering policy",
		"layer": "No dm-crypt layer detected", "age": "Hours since last success", "uptime": "Hours since the service completed successfully", "limit": "Allowed age in hours", "timer": "A timer alone does not confirm a successful backup",
		"days": "Days remaining", "invalid": "Invalid certificate file", "tool.arch-audit": "Check installed packages against Arch security advisories",
	}
	c := sdk.Check{ID: id, Name: name, Version: "1.0.0", Category: "security", Profiles: []string{"security"}, Platforms: []string{"linux"},
		Execution: &sdk.Execution{Cost: "periodic"}, Requires: []string{id}, Translations: sdk.Translations{"en": words}, Run: func(in sdk.Input) sdk.Result { return evaluate(in, id, name) }}
	if id == "security.audit" {
		c.Platforms = []string{"arch"}
		c.Execution.Network = true
		c.Tools = []sdk.Tool{{Binary: "arch-audit", Description: "Проверить установленные пакеты по бюллетеням Arch", Packages: map[string]string{"arch": "arch-audit"}}}
	}
	sdk.Register(c)
}

func evaluate(in sdk.Input, id, name string) sdk.Result {
	devices, err := sdk.Fact[[]facts.Device](in, id)
	if err != nil || devices == nil {
		return sdk.Unknown(in.Text("unknown", "Нет данных"))
	}
	if id == "security.audit" {
		return audit(in, devices)
	}
	if len(devices) == 0 {
		return sdk.Skip(in.Text("empty", "Подходящий источник или настройки не обнаружены"))
	}
	if id == "security.backups" {
		return backups(in, devices)
	}
	title := in.Text("name", name)
	r := sdk.Info(title)
	active := false
	for _, d := range devices {
		line := d.Name + " · " + d.State
		if d.State == "active" {
			active = true
		}
		switch id {
		case "security.certificates":
			line = certificate(in, d, &r)
		case "security.encryption":
			if d.State == "no-crypt-layer" {
				line = d.Name + " · " + in.Text("layer", "Слой dm-crypt не найден")
			}
		}
		r.Details = append(r.Details, line)
	}
	if id == "security.firewall" || id == "security.autoupdates" {
		if !active {
			r.Message += " · " + in.Text("inactive", "Нет активных служб среди проверенных")
		}
		if id == "security.firewall" {
			r.Details = append(r.Details, in.Text("services", "По состоянию служб нельзя определить правила фильтрации"))
		}
	}
	if len(r.Details) == 1 {
		r.Message = r.Details[0]
		r.Details = nil
	}
	return r
}

func certificate(in sdk.Input, d facts.Device, r *sdk.Result) string {
	days, ok := d.Values["days"]
	if !ok {
		if r.Status != "WARN" {
			r.Status = "UNKNOWN"
		}
		return d.Name + " · " + in.Text("invalid", "Некорректный файл сертификата")
	}
	if days <= 30 || d.Values["pending"] == 1 {
		r.Status = "WARN"
	}
	return fmt.Sprintf("%s · %s · %s %.0f", d.Name, d.State, in.Text("days", "Осталось дней"), days)
}

func audit(in sdk.Input, v []facts.Device) sdk.Result {
	r := sdk.Pass(fmt.Sprintf("%s · %d", in.Text("audit", "Пакеты в отчёте arch-audit"), len(v)))
	if len(v) > 0 {
		r.Status = "WARN"
	}
	for _, item := range v[:min(len(v), 60)] {
		r.Details = append(r.Details, item.Name)
	}
	return r
}

func backups(in sdk.Input, v []facts.Device) sdk.Result {
	d := v[0]
	if strings.HasSuffix(d.Name, ".timer") {
		r := sdk.Unknown(in.Text("timer", "Таймер не подтверждает успешное создание копии"))
		for _, unit := range v {
			line := unit.Name + " · " + unit.State
			if hours, ok := unit.Values["hours"]; ok {
				line += fmt.Sprintf(" · %s %.1f", in.Text("uptime", "Часов после успешного завершения службы"), hours)
				r.Status = "INFO"
			}
			r.Details = append(r.Details, line)
		}
		return r
	}
	if d.State == "disabled" {
		return sdk.Skip(in.Text("empty", "Подходящий источник или настройки не обнаружены"))
	}
	hours, ok := d.Values["hours"]
	limit := d.Values["max_age_hours"]
	if !ok || limit <= 0 {
		return sdk.Unknown(in.Text("unknown", "Нет данных"))
	}
	r := sdk.Pass(fmt.Sprintf("%s · %.1f", in.Text("age", "Часов после последней успешной копии"), hours))
	r.Details = []string{fmt.Sprintf("%s · %.0f", in.Text("limit", "Допустимый возраст в часах"), limit)}
	if hours > limit {
		r.Status = "WARN"
	}
	return r
}
