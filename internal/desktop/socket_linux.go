package desktop

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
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

func socketPath(create bool) (string, error) {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("не задан XDG_RUNTIME_DIR")
	}
	if err := privateDir(dir); err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "doctor")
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
