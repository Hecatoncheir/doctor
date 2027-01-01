//go:build linux || darwin

package desktop

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"syscall"

	"golang.org/x/sys/unix"
)

func privateDir(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
		return fmt.Errorf("нужен закрытый каталог текущего пользователя: %s", dir)
	}
	return nil
}

func socketDir() (string, error) {
	if runtime.GOOS == "darwin" {
		return fmt.Sprintf("/private/tmp/doctor-%d", os.Getuid()), nil
	}
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("не задан XDG_RUNTIME_DIR")
	}
	if err := privateDir(dir); err != nil {
		return "", err
	}
	return filepath.Join(dir, "doctor"), nil
}

func socketPath(create bool) (string, error) {
	dir, err := socketDir()
	if err != nil {
		return "", err
	}
	if create {
		if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
			return "", err
		}
	}
	if err := privateDir(dir); err != nil {
		return "", err
	}
	return filepath.Join(dir, "desktop-v1.sock"), nil
}

// Блокировка каталога живёт до закрытия слушателя, в том числе при очистке старого сокета.
func listen() (net.Listener, func(), error) {
	path, err := socketPath(true)
	if err != nil {
		return nil, nil, err
	}
	lock, err := os.Open(filepath.Dir(path))
	if err != nil {
		return nil, nil, err
	}
	fail := func(err error) (net.Listener, func(), error) { lock.Close(); return nil, nil, err }
	if err = unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return fail(fmt.Errorf("сервис Doctor Desktop уже запущен: %w", err))
	}
	info, err := os.Lstat(path)
	if err == nil {
		if info.Mode()&os.ModeSocket == 0 {
			return fail(fmt.Errorf("путь сокета занят"))
		}
		if err = os.Remove(path); err != nil {
			return fail(err)
		}
	} else if !os.IsNotExist(err) {
		return fail(err)
	}
	l, err := net.Listen("unix", path)
	if err != nil {
		return fail(err)
	}
	if err = os.Chmod(path, 0600); err != nil {
		l.Close()
		return fail(err)
	}
	return l, func() { l.Close(); lock.Close() }, nil
}

func available() bool {
	path, err := socketPath(false)
	if err != nil {
		return false
	}
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&os.ModeSocket != 0
}

func dial(ctx context.Context, path string) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, "unix", path)
}
