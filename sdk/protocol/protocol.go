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
	Status  string `json:"status"`
	Message string `json:"message"`
}

type Capacity struct {
	Total     uint64 `json:"total"`
	Available uint64 `json:"available"`
}

type ArchPackages struct {
	Code int    `json:"code"`
	Yay  string `json:"yay"`
}
