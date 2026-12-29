//go:build !minimal

package main

import "embed"

//go:embed builtin/*.wasm
var bundled embed.FS

const variant = "doctor"
