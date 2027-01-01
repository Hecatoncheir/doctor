package app

import (
	"errors"
	"io/fs"
	"os/exec"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/internal/presentation"
	"github.com/Hecatoncheir/doctor/sdk"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

// Дополняем результат, сохраняя статус, сообщение и подробности WASM.
func explainUnavailable(style presentation.Style, id string, input p.Input, err error, r p.Result) p.Result {
	if r.Status != "UNKNOWN" {
		return r
	}
	key := unavailableReason(id, input, err)
	r.Details = append([]string{style.Text("unknown." + key)}, r.Details...)
	return r
}

func unavailableReason(id string, input p.Input, err error) string {
	switch {
	case errors.Is(err, fs.ErrPermission):
		if id == "memory.modules" {
			return "smbios"
		}
		if id == "arch.initramfs" {
			return "boot"
		}
		return "permission"
	case errors.Is(err, exec.ErrNotFound):
		return "tool"
	case errors.Is(err, errors.ErrUnsupported):
		return "unsupported"
	}

	switch id {
	case "graphics.vulkan":
		v, _ := sdk.Fact[facts.Vulkan](input, id)
		if v.Error == "missing" {
			return "vulkanTool"
		}
		return "vulkan"
	case "system.restart", "system.zombies":
		v, _ := sdk.Fact[facts.ProcessState](input, id)
		if v.Skipped > 0 {
			return "processes"
		}
	case "memory.ecc":
		return "edac"
	case "cpu.throttling":
		return "throttle"
	}
	return "data"
}
