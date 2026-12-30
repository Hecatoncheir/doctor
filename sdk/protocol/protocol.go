// Package protocol описывает сообщения WASI.
package protocol

import (
	"encoding/json"
	"strconv"
	"strings"
)

type Translations map[string]map[string]string

// API — версия формата сообщений между Doctor и WASM.
const API = 1

type Manifest struct {
	Category     string       `json:"category,omitempty"`
	Profiles     []string     `json:"profiles,omitempty"`
	Monitoring   *Monitoring  `json:"monitoring,omitempty"`
	Execution    *Execution   `json:"execution,omitempty"`
	API          int          `json:"api"`
	ID           string       `json:"id"`
	Version      string       `json:"version"`
	Name         string       `json:"name"`
	Platforms    []string     `json:"platforms,omitempty"`
	Recommended  bool         `json:"recommended,omitempty"`
	Requires     []string     `json:"requires,omitempty"`
	Tools        []Tool       `json:"tools,omitempty"`
	Translations Translations `json:"translations,omitempty"`
}

type Tool struct {
	Binary      string            `json:"binary"`
	Description string            `json:"description"`
	Packages    map[string]string `json:"packages,omitempty"`
}

type Input struct {
	OS       string                     `json:"os"`
	Arch     string                     `json:"arch"`
	Distro   string                     `json:"distro"`
	Facts    map[string]json.RawMessage `json:"facts"`
	Language string                     `json:"language,omitempty"`
	Messages map[string]string          `json:"messages,omitempty"`
}

// Text подставляет значения один раз. Перевод не является форматной строкой Go.
func (in Input) Text(key, fallback string, args ...string) string {
	text := in.Messages[key]
	if text == "" {
		text = fallback
	}
	if len(args) == 0 {
		return text
	}
	pairs := make([]string, 0, 2*len(args))
	for i, v := range args {
		pairs = append(pairs, "{"+strconv.Itoa(i)+"}", v)
	}
	return strings.NewReplacer(pairs...).Replace(text)
}

type Result struct {
	Metrics     []Metric `json:"metrics,omitempty"`
	Status      string   `json:"status"`
	Message     string   `json:"message"`
	Details     []string `json:"details,omitempty"`
	UsedPercent *float64 `json:"used_percent,omitempty"`
}

type Capacity struct {
	Total     uint64 `json:"total"`
	Available uint64 `json:"available"`
}

type ArchPackages struct {
	Code int    `json:"code"`
	Yay  string `json:"yay"`
}

// Temperature сохраняет идентификатор чипа даже при наличии модели устройства.
type Temperature struct {
	Chip    string  `json:"chip"`
	Device  string  `json:"device,omitempty"`
	Label   string  `json:"label"`
	Celsius float64 `json:"celsius"`
}

// NVMeHealth описывает один контроллер, без серийного номера и путей пользователя.
type NVMeHealth struct {
	State       string   `json:"state,omitempty"`
	Temperature *float64 `json:"temperature,omitempty"`
	Max         *float64 `json:"max,omitempty"`
	Critical    *float64 `json:"critical,omitempty"`
	Controller  string   `json:"controller"`
	Model       string   `json:"model,omitempty"`
	Error       string   `json:"error,omitempty"`
	SMART       *SMART   `json:"smart,omitempty"`
}

// SMART отличает пропущенное поле от измеренного нуля.
type SMART struct {
	Warning     *uint8       `json:"critical_warning"`
	Spare       *uint8       `json:"avail_spare"`
	Threshold   *uint8       `json:"spare_thresh"`
	Used        *uint8       `json:"percent_used"`
	MediaErrors *json.Number `json:"media_errors"`
}
