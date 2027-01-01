// Package background управляет только собственными юнитами текущего пользователя.
package background

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const service = "doctor-monitor.service"
const timer = "doctor-monitor.timer"
const marker = "# Doctor managed v1\n"
const schedule = marker + `[Unit]
Description=Doctor

[Timer]
OnActiveSec=1min
OnUnitActiveSec=15min
AccuracySec=15s
Unit=doctor-monitor.service

[Install]
WantedBy=timers.target
`

type Timer struct {
	Config, Exe string
	Run         func(context.Context, ...string) error
}

func New(config string) Timer {
	exe, _ := os.Executable()
	return Timer{Config: config, Exe: exe, Run: func(ctx context.Context, args ...string) error {
		ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "systemctl", append([]string{"--user"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("systemctl --user %s: %w · %s", args[0], err, strings.TrimSpace(string(out)))
		}
		return nil
	}}
}

func (t Timer) path(name string) string {
	return filepath.Join(filepath.Dir(filepath.Dir(t.Config)), "systemd", "user", name)
}

func (t Timer) state() string { return filepath.Join(filepath.Dir(t.Config), "background.json") }

func (t Timer) Supported() bool {
	if runtime.GOOS != "linux" || !filepath.IsAbs(t.Config) || !filepath.IsAbs(t.Exe) || strings.ContainsAny(t.Exe, "\r\n") {
		return false
	}
	if _, err := exec.LookPath("systemctl"); err != nil {
		return false
	}
	_, err := os.Stat("/run/systemd/system")
	return err == nil
}

func (t Timer) unit() string {
	path := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "%", "%%", "$", "$$").Replace(t.Exe)
	return marker + "[Unit]\nDescription=Doctor\n[Service]\nType=oneshot\nNoNewPrivileges=yes\nTimeoutStartSec=5min\nExecStart=\"" + path + "\" background run\n"
}

func (t Timer) owned(name string) (bool, error) {
	path := t.path(name)
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("ожидался обычный файл %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	if !strings.HasPrefix(string(data), marker) {
		return false, fmt.Errorf("обнаружен чужой файл %s", path)
	}
	return true, nil
}

func (t Timer) Installed() bool {
	if t.Config == "" {
		return false
	}
	ok, _ := t.owned(timer)
	return ok
}

func (t Timer) Status(ctx context.Context) map[string]bool {
	supported := t.Supported()
	installed := t.Installed()
	active := installed && supported && t.Run(ctx, "is-active", "--quiet", timer) == nil
	return map[string]bool{"supported": supported, "installed": installed, "active": active}
}

func (t Timer) Plan(ctx context.Context, enable bool) ([]string, func(context.Context) error, error) {
	if !t.Supported() {
		return nil, nil, errors.New("нужен пользовательский сеанс systemd")
	}
	for _, name := range []string{timer, service} {
		found, err := t.owned(name)
		if err != nil {
			return nil, nil, err
		}
		if enable && found {
			return nil, nil, errors.New("сначала отключите прежний таймер Doctor")
		}
	}
	if err := t.Run(ctx, "show", "--property=Version"); err != nil {
		return nil, nil, err
	}
	details := []string{t.path(service), t.path(timer), t.state()}
	if !enable {
		if !t.Installed() {
			return nil, nil, errors.New("таймер Doctor не установлен")
		}
		return append(details, "systemctl --user disable --now "+timer), t.disable, nil
	}
	return append(details, t.Exe+" background run", "systemctl --user enable --now "+timer), t.enable, nil
}

func create(path, data string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(data)
	if err = errors.Join(err, f.Close()); err != nil {
		_ = os.Remove(path)
	}
	return err
}

func (t Timer) enable(ctx context.Context) error {
	if err := os.MkdirAll(filepath.Dir(t.path(service)), 0700); err != nil {
		return err
	}
	if err := create(t.path(service), t.unit()); err != nil {
		return err
	}
	if err := create(t.path(timer), schedule); err != nil {
		return errors.Join(err, os.Remove(t.path(service)))
	}
	for _, args := range [][]string{{"daemon-reload"}, {"enable", "--now", timer}, {"is-enabled", "--quiet", timer}, {"is-active", "--quiet", timer}} {
		if err := t.Run(ctx, args...); err != nil {
			return errors.Join(err, t.disable(context.WithoutCancel(ctx)))
		}
	}
	return nil
}

func (t Timer) disable(ctx context.Context) error {
	var files []string
	for _, name := range []string{service, timer} {
		owned, err := t.owned(name)
		if err != nil {
			return err
		}
		if owned {
			files = append(files, t.path(name))
		}
	}
	if err := t.Run(ctx, "disable", "--now", timer); err != nil {
		return err
	}
	if err := t.Run(ctx, "stop", service); err != nil {
		return err
	}
	for _, file := range append(files, t.state()) {
		if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return t.Run(ctx, "daemon-reload")
}
