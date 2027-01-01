package desktop

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	pb "github.com/Hecatoncheir/doctor/internal/desktop/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func runtimeDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "doctor-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	t.Setenv("XDG_RUNTIME_DIR", dir)
	return dir
}

func TestPrivateSocket(t *testing.T) {
	dir := runtimeDir(t)
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := socketPath(true); err == nil {
		t.Fatal("доступен другим пользователям")
	}
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dir, filepath.Join(dir, "doctor")); err != nil {
		t.Fatal(err)
	}
	if _, err := socketPath(true); err == nil {
		t.Fatal("символическая ссылка")
	}
}

func TestWatch(t *testing.T) {
	runtimeDir(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	in, stop := io.Pipe()
	defer stop.Close()
	addr, out := io.Pipe()
	defer addr.Close()
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, in, out, nil, nil) }()
	if _, err := addr.Read(make([]byte, 256)); err != nil {
		t.Fatal(err)
	}
	path, err := socketPath(false)
	if err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil || st.Mode().Perm() != 0600 {
		t.Fatal("права сокета", err)
	}
	if _, _, err := listen(); err == nil {
		t.Fatal("два владельца")
	}
	conn, err := grpc.NewClient("unix://"+path, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	c := pb.NewDesktopClient(conn)
	stream, err := c.Watch(ctx, &pb.Cursor{})
	if err != nil {
		t.Fatal(err)
	}
	ready, err := stream.Recv()
	if err != nil || ready.Phase != pb.Event_READY {
		t.Fatal(ready, err)
	}
	p := NewPublisher()
	defer p.Close()
	for i := range 2 {
		p.Emit(&pb.Event{Phase: pb.Event_STARTED, Session: "s", Operation: "op", Tool: "doctor_check"})
		e, err := stream.Recv()
		if err != nil || e.Sequence != int64(i+1) || e.Replayed {
			t.Fatal(e, err)
		}
	}
	replay, err := c.Watch(ctx, &pb.Cursor{Instance: ready.Instance, After: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = replay.Recv(); err != nil {
		t.Fatal(err)
	}
	e, err := replay.Recv()
	if err != nil || e.Sequence != 2 || !e.Replayed {
		t.Fatal(e, err)
	}
	stop.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if _, err = os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("сокет остался", err)
	}
}
func TestGap(t *testing.T) {
	s := newServer(nil)
	if e, _ := s.next(-1); e == nil || e.Phase != pb.Event_GAP {
		t.Fatal("неверная позиция курсора", e)
	}
	for range capacity + 7 {
		_, err := s.Publish(t.Context(), &pb.Event{Session: "s", Operation: "op", Phase: pb.Event_COMPLETED})
		if err != nil {
			t.Fatal(err)
		}
	}
	e, _ := s.next(0)
	if e.Phase != pb.Event_GAP || e.Sequence != 7 {
		t.Fatal(e)
	}
	e, _ = s.next(7)
	if e.Sequence != 8 {
		t.Fatal(e)
	}
}

func TestAppearanceOwner(t *testing.T) {
	s := newServer(nil)
	s.owner = "private"
	s.appearance = func(*pb.AppearanceRequest) (*pb.AppearanceSettings, error) { return &pb.AppearanceSettings{}, nil }
	if _, err := s.Appearance(t.Context(), &pb.AppearanceRequest{}); err != nil {
		t.Fatal(err)
	}
	for _, q := range []*pb.AppearanceRequest{{Language: "en"}, {Owner: "other", Theme: "doctor"}, {Mode: "dark"}} {
		if _, err := s.Appearance(t.Context(), q); err == nil {
			t.Fatal("запись без ключа")
		}
	}
	if _, err := s.Appearance(t.Context(), &pb.AppearanceRequest{Owner: s.owner, Language: "en"}); err != nil {
		t.Fatal(err)
	}
}
