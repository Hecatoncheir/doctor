package host

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRecovery(t *testing.T) {
	fail := journalRow{Boot: "boot", PID: "22", UID: "1000", Comm: "systemd", UserUnit: "private.service", MessageID: "be02cf6855d2428ba40df7e9d022f03d", JobResult: "failed", Level: "3", Stamp: "1000000"}
	ok := fail
	ok.MessageID, ok.JobResult, ok.Level, ok.Stamp = "39f53479d3a045ac8e11786248231fbf", "done", "6", "2000000"
	run := func(rows ...journalRow) string {
		var buf strings.Builder
		for _, row := range rows {
			if err := json.NewEncoder(&buf).Encode(row); err != nil {
				t.Fatal(err)
			}
		}
		groups, err := parseJournal([]byte(buf.String()), nil)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(groups["system.journal"])
		if strings.Contains(string(b), "private") {
			t.Fatal(string(b))
		}
		return string(b)
	}
	if s := run(fail, ok, fail); !strings.Contains(s, "user.recovered") || !strings.Contains(s, "user.failed") {
		t.Fatal(s)
	}
	for _, change := range []func(*journalRow){
		func(r *journalRow) { r.UID = "1001" },
		func(r *journalRow) { r.Boot = "old" },
		func(r *journalRow) { r.UserUnit = "other.service" },
		func(r *journalRow) { r.Unit = r.UserUnit; r.UserUnit = "" },
		func(r *journalRow) { r.Stamp = "1" },
		func(r *journalRow) { r.JobResult = "failed" },
	} {
		other := ok
		change(&other)
		if s := run(fail, other); strings.Contains(s, "recovered") || !strings.Contains(s, "user.failed") {
			t.Fatal(s)
		}
	}
	fail.PID, fail.UID, fail.Unit, fail.UserUnit = "1", "0", fail.UserUnit, ""
	ok.PID, ok.UID, ok.Unit, ok.UserUnit = "1", "0", ok.UserUnit, ""
	if s := run(fail, ok); !strings.Contains(s, "system.recovered") {
		t.Fatal(s)
	}
}

func TestLoginRecovery(t *testing.T) {
	failure := journalRow{Boot: "boot", PID: "9", UID: "1000", Comm: "gdm-session-wor", Level: "3", Stamp: "1000000"}
	failure.Message, _ = json.Marshal("gkr-pam: unable to locate daemon control file")
	success := failure
	success.Message, _ = json.Marshal("gkr-pam: unlocked login keyring")
	success.Stamp, success.Level = "2000000", "6"
	for _, test := range []struct{ pid, kind string }{{"9", "keyring.recovered"}, {"10", "keyring.failed"}} {
		success.PID = test.pid
		var b strings.Builder
		for _, row := range []journalRow{failure, success} {
			if err := json.NewEncoder(&b).Encode(row); err != nil {
				t.Fatal(err)
			}
		}
		v, err := parseJournal([]byte(b.String()), nil)
		g := v["system.journal"]
		if err != nil || len(g) != 1 || g[0].Kind != test.kind || g[0].First != "1970-01-01T00:00:01Z" {
			t.Fatal(g, err)
		}
	}
}
