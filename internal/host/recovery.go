package host

import "strings"

// Имена служб и учётных записей нужны только до окончания разбора одной загрузки.
type journalJob struct{ boot, uid, pid, scope, unit string }
type failure struct {
	at         int64
	kind, when string
}
type recoveries map[journalJob][]failure

func (r journalRow) job(msg string) (journalJob, bool, bool) {
	key := journalJob{boot: r.Boot, uid: r.UID, pid: r.PID}
	if r.Boot == "" || r.UID == "" || r.PID == "" || r.Transport == "kernel" {
		return key, false, false
	}
	if r.Comm == "gdm-session-wor" {
		key.scope = "keyring"
		return key, msg == "gkr-pam: unable to locate daemon control file", msg == "gkr-pam: unlocked login keyring"
	}
	if r.Comm != "systemd" {
		return key, false, false
	}
	switch {
	case r.UserUnit != "" && r.Unit == "":
		key.scope, key.unit = "user", r.UserUnit
	case r.Unit != "" && r.UserUnit == "" && r.PID == "1":
		key.scope, key.unit = "system", r.Unit
	default:
		return key, false, false
	}
	if !strings.HasSuffix(key.unit, ".service") {
		return key, false, false
	}
	// SD_MESSAGE_UNIT_FAILED и SD_MESSAGE_UNIT_STARTED не зависят от локали.
	return key, r.MessageID == "be02cf6855d2428ba40df7e9d022f03d" && r.JobResult == "failed", r.MessageID == "39f53479d3a045ac8e11786248231fbf" && r.JobResult == "done"
}

// Успех закрывает только предыдущие ошибки этой же службы. Более серьёзные события сохраняются.
func (pending recoveries) observe(groups eventGroups, row journalRow, stamp int64, when, msg string) bool {
	key, failed, success := row.job(msg)
	if failed && row.Level == "3" {
		pending[key] = append(pending[key], failure{stamp, key.scope + ".failed", when})
		return true
	}
	if success && row.Level == "6" {
		for _, f := range pending[key] {
			kind := f.kind
			if stamp > f.at {
				kind = key.scope + ".recovered"
			}
			groups.record("system.journal", kind, f.when)
		}
		delete(pending, key)
	}
	return false
}
