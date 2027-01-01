package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/presentation"
	p "github.com/Hecatoncheir/doctor/sdk/protocol"
)

func TestUnavailable(t *testing.T) {
	denied := fmt.Errorf("stat: %w", fs.ErrPermission)
	for _, tc := range []struct {
		id, raw, key string
		err          error
	}{
		{"arch.initramfs", "", "boot", denied},
		{"memory.modules", "", "smbios", denied},
		{"memory.modules", "", "unsupported", errors.ErrUnsupported},
		{"memory.modules", "[]", "data", nil},
		{"graphics.vulkan", "{\"error\":\"missing\"}", "vulkanTool", nil},
		{"graphics.vulkan", "{\"error\":\"query\"}", "vulkan", nil},
		{"system.restart", "{\"skipped\":2}", "processes", nil},
		{"system.zombies", "{\"skipped\":0}", "data", nil},
		{"memory.ecc", "[]", "edac", nil},
		{"cpu.throttling", "{}", "throttle", nil},
		{"external", "", "permission", denied},
		{"external", "", "tool", exec.ErrNotFound},
	} {
		input := p.Input{Facts: map[string]json.RawMessage{tc.id: json.RawMessage(tc.raw)}}
		for _, lang := range []string{"ru", "en"} {
			style := presentation.Builtin(lang)
			r := p.Result{Status: "UNKNOWN", Message: "source", Details: []string{"detail"}}
			got := explainUnavailable(style, tc.id, input, tc.err, r)
			want := style.Language.Messages["unknown."+tc.key]
			if want == "" || got.Status != r.Status || got.Message != r.Message || len(got.Details) != 2 || got.Details[0] != want || got.Details[1] != "detail" {
				t.Errorf("%s %s %s: %+v", lang, tc.id, tc.key, got)
			}
			r.Status = "WARN"
			if len(explainUnavailable(style, tc.id, input, tc.err, r).Details) != 1 {
				t.Fatal(tc)
			}
		}
	}
}
