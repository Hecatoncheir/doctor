package systemcheck

import (
	"strings"
	"testing"

	"github.com/Hecatoncheir/doctor/internal/facts"
	"github.com/Hecatoncheir/doctor/sdk"
)

func TestRecoveryText(t *testing.T) {
	input := sdk.Input{Messages: map[string]string{"user.recovered": "Recovered unit", "recovered": "restored"}}
	group := facts.EventGroup{Kind: "user.recovered", Count: 2, First: "1", Last: "3"}
	result := eventReport(input, "system.journal", []facts.EventGroup{group})
	if result.Status != "INFO" || !strings.Contains(result.Message, "restored 2") || !strings.Contains(result.Details[0], "Recovered unit") {
		t.Fatal(result)
	}
}

func TestWaitOnline(t *testing.T) {
	for _, test := range []struct {
		value *bool
		want  string
	}{{nil, "не удалось"}, {new(true), "входит"}, {new(false), "вне"}} {
		lines := waitAdvice(sdk.Input{}, facts.StartupUnit{Critical: test.value})
		if !strings.Contains(lines[0], test.want) || !strings.Contains(lines[1], "--reverse") {
			t.Fatal(lines)
		}
	}
}
