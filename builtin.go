//go:build !minimal

package main

import "embed"

//go:embed builtin/official.wasm
var bundled embed.FS

const variant = "doctor"
