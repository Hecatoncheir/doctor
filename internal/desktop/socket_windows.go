package desktop

import (
	"context"
	"errors"
	"net"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

func userSID() (string, error) {
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	return u.User.Sid.String(), nil
}

func pipeName(sid string) string { return `\\.\pipe\doctor-desktop-v1-` + sid }

func socketPath(bool) (string, error) {
	sid, err := userSID()
	return pipeName(sid), err
}

func listen() (net.Listener, func(), error) {
	sid, err := userSID()
	if err != nil {
		return nil, nil, err
	}
	l, err := winio.ListenPipe(pipeName(sid), &winio.PipeConfig{
		SecurityDescriptor: "D:P(A;;GA;;;" + sid + ")",
		InputBufferSize:    65536, OutputBufferSize: 65536,
	})
	if err != nil {
		return nil, nil, err
	}
	return l, func() { l.Close() }, nil
}

// У канала нет файла на диске. Отсутствие сервера определяет фоновый dial.
func available() bool { return true }

func dial(ctx context.Context, path string) (net.Conn, error) {
	c, err := winio.DialPipeContext(ctx, path)
	if err != nil {
		return nil, err
	}
	if err = verifyServer(c, path); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

// Имя предсказуемо. Перед отправкой событий проверяем пользователя процесса сервера.
func verifyServer(c net.Conn, path string) error {
	fd, ok := c.(interface{ Fd() uintptr })
	if !ok {
		return errors.New("нет дескриптора канала")
	}
	var pid uint32
	if err := windows.GetNamedPipeServerProcessId(windows.Handle(fd.Fd()), &pid); err != nil {
		return err
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(process)
	var token windows.Token
	if err = windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token); err != nil {
		return err
	}
	defer token.Close()
	u, err := token.GetTokenUser()
	if err != nil {
		return err
	}
	if pipeName(u.User.Sid.String()) != path {
		return errors.New("канал Doctor принадлежит другому пользователю")
	}
	return nil
}
