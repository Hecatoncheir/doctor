// Package pacnew готовит локальное построчное слияние конфигурации Arch Linux.
package pacnew

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

type Hunk struct {
	Start    int
	Old, New []string
}

// Общие начало и конец не занимают места в таблице наибольшей общей подпоследовательности.
func diff(a, b []string) ([]Hunk, error) {
	offset := 0
	for len(a) > 0 && len(b) > 0 && a[0] == b[0] {
		a, b = a[1:], b[1:]
		offset++
	}
	for len(a) > 0 && len(b) > 0 && a[len(a)-1] == b[len(b)-1] {
		a, b = a[:len(a)-1], b[:len(b)-1]
	}
	if (int64(len(a))+1)*(int64(len(b))+1) > 4<<20 {
		return nil, errors.New("слишком много строк для интерактивного сравнения")
	}
	width := len(b) + 1
	table := make([]int, (len(a)+1)*width)
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			k := i*width + j
			if a[i] == b[j] {
				table[k] = table[k+width+1] + 1
			} else {
				table[k] = max(table[k+1], table[k+width])
			}
		}
	}
	var changes []Hunk
	same := func(i, j int) bool { return i < len(a) && j < len(b) && a[i] == b[j] }
	for i, j := 0, 0; i < len(a) || j < len(b); {
		if same(i, j) {
			i++
			j++
			continue
		}
		start, from := i, j
		for i < len(a) || j < len(b) {
			if same(i, j) {
				break
			}
			k := i*width + j
			if j == len(b) || i < len(a) && table[k+width] >= table[k+1] {
				i++
			} else {
				j++
			}
		}
		changes = append(changes, Hunk{offset + start, a[start:i], b[from:j]})
	}
	return changes, nil
}

func selection(ids []string, count int) (map[int]bool, error) {
	chosen := map[int]bool{}
	for _, id := range ids {
		n, err := strconv.Atoi(id)
		if err != nil || n < 1 || n > count || chosen[n] || strconv.Itoa(n) != id {
			return nil, errors.New("некорректный номер фрагмента")
		}
		chosen[n] = true
	}
	return chosen, nil
}

func combine(lines []string, changes []Hunk, chosen map[int]bool) string {
	var result strings.Builder
	pos := 0
	for i, h := range changes {
		if !chosen[i+1] {
			continue
		}
		result.WriteString(strings.Join(lines[pos:h.Start], ""))
		result.WriteString(strings.Join(h.New, ""))
		pos = h.Start + len(h.Old)
	}
	result.WriteString(strings.Join(lines[pos:], ""))
	return result.String()
}

// В шаблоне locale.gen оставляем включёнными уже выбранные локали.
func preserveLocales(current, next []string) []string {
	active := map[string]string{}
	var keys []string
	for _, line := range current {
		key := localeKey(line)
		if key != "" && !strings.HasPrefix(strings.TrimSpace(line), "#") && active[key] == "" {
			active[key] = line
			keys = append(keys, key)
		}
	}
	for _, line := range next {
		if !strings.HasPrefix(strings.TrimSpace(line), "#") {
			delete(active, localeKey(line))
		}
	}
	out := slices.Clone(next)
	for i, line := range out {
		key := localeKey(line)
		if old, ok := active[key]; ok {
			out[i] = strings.TrimSuffix(old, "\n") + "\n"
			delete(active, key)
		}
	}
	for _, key := range keys {
		if old, ok := active[key]; ok {
			if len(out) > 0 && !strings.HasSuffix(out[len(out)-1], "\n") {
				out[len(out)-1] += "\n"
			}
			out = append(out, strings.TrimSuffix(old, "\n")+"\n")
		}
	}
	return out
}

func localeKey(line string) string {
	value, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(line), "#"), "#")
	fields := strings.Fields(value)
	if len(fields) != 2 {
		return ""
	}
	return strings.Join(fields, " ")
}
