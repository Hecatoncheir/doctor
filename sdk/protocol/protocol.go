// Package protocol описывает сообщения WASI.
package protocol

import "encoding/json"

// API — версия формата сообщений между Doctor и WASM.
const API = 1

type Manifest struct {
	API         int      `json:"api"`
	ID          string   `json:"id"`
	Version     string   `json:"version"`
	Name        string   `json:"name"`
	Platforms   []string `json:"platforms,omitempty"`
	Recommended bool     `json:"recommended,omitempty"`
	Requires    []string `json:"requires,omitempty"`
	Tools       []Tool   `json:"tools,omitempty"`
}

type Tool struct {
	Binary      string            `json:"binary"`
	Description string            `json:"description"`
	Packages    map[string]string `json:"packages,omitempty"`
}

type Input struct {
	OS     string                     `json:"os"`
	Arch   string                     `json:"arch"`
	Distro string                     `json:"distro"`
	Facts  map[string]json.RawMessage `json:"facts"`
}

type Result struct {
	Status  string   `json:"status"`
	Message string   `json:"message"`
	Details []string `json:"details,omitempty"`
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
	Controller string `json:"controller"`
	Model      string `json:"model,omitempty"`
	Error      string `json:"error,omitempty"`
	SMART      *SMART `json:"smart,omitempty"`
}

// SMART отличает пропущенное поле от измеренного нуля.
type SMART struct {
	Warning     *uint8       `json:"critical_warning"`
	Spare       *uint8       `json:"avail_spare"`
	Threshold   *uint8       `json:"spare_thresh"`
	Used        *uint8       `json:"percent_used"`
	MediaErrors *json.Number `json:"media_errors"`
}
