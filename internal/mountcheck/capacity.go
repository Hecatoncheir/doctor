// Package mountcheck рассчитывает доступный запас по локальным файловым системам в WASM.
package mountcheck

import (
	"fmt"
	"strings"

	"github.com/Hecatoncheir/doctor/sdk"
)

type Kind int

const (
	Space Kind = iota
	Inodes
)

func Capacity(in sdk.Input, kind Kind) sdk.Result {
	mounts, _ := sdk.Fact[[]sdk.Mount](in, "storage.mounts")
	r := sdk.Unknown(in.Text("missing", "Нет счётчиков файловых систем"))
	lowest := 101.
	for _, m := range mounts {
		if len(r.Details) >= 200 {
			break
		}
		label := m.Path + " · " + m.Device + " · " + m.Type
		if m.ReadOnly {
			r.Details = append(r.Details, label+" · "+in.Text("readonly", "Только чтение"))
			continue
		}
		c := m.Space
		if kind == Inodes {
			c = m.Inodes
		}
		if c.Total == 0 || c.Available > c.Total {
			r.Details = append(r.Details, label+" · "+in.Text("unavailable", "Нет данных"))
			continue
		}
		free := 100 * float64(c.Available) / float64(c.Total)
		value := fmt.Sprintf("%d inode", c.Available)
		if kind == Space {
			value = fmt.Sprintf("%.2f %s", float64(c.Available)/(1<<30), in.Text("unit", "ГиБ"))
		}
		line := fmt.Sprintf("%s · %s %s (%.1f %%)", label, in.Text("free", "свободно"), value, free)
		if kind == Space && free < 10 {
			line += " · " + in.Text("release", "до 10% освободите {0} ГиБ", spaceNeeded(c.Total, c.Available))
		}
		r.Details = append(r.Details, line)
		key := "fs." + strings.ReplaceAll(m.Device, ":", "_") + ".used"
		r.Metrics = append(r.Metrics, sdk.Percent(key, label, 100-free))
		if free < lowest {
			lowest = free
			r.Message = fmt.Sprintf("%s · %s %s (%.1f %%)", m.Path, in.Text("free", "свободно"), value, free)
			r.Status = status(free)
		}
	}
	return r
}

func status(free float64) string {
	switch {
	case free < 5:
		return "CRITICAL"
	case free < 10:
		return "WARN"
	default:
		return "PASS"
	}
}

// Округляем вверх до сотых ГиБ. Дробную часть считаем отдельно во избежание переполнения.
func spaceNeeded(total, available uint64) string {
	const gib = 1 << 30
	delta := Needed(total, available)
	hundredths := delta/gib*100 + (delta%gib*100+gib-1)/gib
	return fmt.Sprintf("%d.%02d", hundredths/100, hundredths%100)
}

// Needed возвращает число байтов, недостающее до 10% свободного места.
func Needed(total, available uint64) uint64 {
	goal := total / 10
	if total%10 != 0 {
		goal++
	}
	return goal - min(goal, available)
}
