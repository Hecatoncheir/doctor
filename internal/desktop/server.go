// Package desktop связывает локальные процессы Doctor с окном текущего пользователя.
package desktop

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"sync"
	"time"

	pb "github.com/Hecatoncheir/doctor/internal/desktop/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

const capacity = 256

type CheckFunc func(context.Context, *pb.CheckRequest, func(*pb.Reading) error) error
type AppearanceFunc func(*pb.AppearanceRequest) (*pb.AppearanceSettings, error)

type server struct {
	owner      string
	settingsMu sync.Mutex
	appearance AppearanceFunc
	pb.UnimplementedDesktopServer
	check    CheckFunc
	instance string
	mu       sync.Mutex
	seq      int64
	ring     [capacity]*pb.Event
	wake     chan struct{}
}

func newServer(check CheckFunc) *server {
	return &server{instance: rand.Text(), wake: make(chan struct{}), check: check}
}

func (s *server) Publish(_ context.Context, e *pb.Event) (*pb.Ack, error) {
	if e.Session == "" || e.Operation == "" || e.Phase < pb.Event_STARTED || e.Phase > pb.Event_GAP {
		return nil, status.Error(codes.InvalidArgument, "некорректное событие")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	e.Replayed = false
	e.Sequence = s.seq
	e.Instance = s.instance
	e.UnixMs = time.Now().UnixMilli()
	s.ring[(s.seq-1)%capacity] = e
	close(s.wake)
	s.wake = make(chan struct{})
	return &pb.Ack{}, nil
}

func (s *server) next(after int64) (*pb.Event, <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if after < 0 || after < s.seq-capacity || after > s.seq {
		return &pb.Event{Phase: pb.Event_GAP, Instance: s.instance, Sequence: max(0, s.seq-capacity)}, nil
	}
	if after == s.seq {
		return nil, s.wake
	}
	return s.ring[after%capacity], nil
}

func (s *server) Watch(c *pb.Cursor, stream grpc.ServerStreamingServer[pb.Event]) error {
	s.mu.Lock()
	replayThrough := s.seq
	s.mu.Unlock()
	after := c.After
	if c.Instance != "" && c.Instance != s.instance {
		after = 0
		if err := stream.Send(&pb.Event{Instance: s.instance, Phase: pb.Event_GAP}); err != nil {
			return err
		}
	}
	if err := stream.Send(&pb.Event{Phase: pb.Event_READY, Instance: s.instance, Sequence: after}); err != nil {
		return err
	}
	for {
		event, wait := s.next(after)
		if event != nil {
			if event.Sequence <= replayThrough {
				event = proto.Clone(event).(*pb.Event)
				event.Replayed = true
			}
			if err := stream.Send(event); err != nil {
				return err
			}
			after = event.Sequence
			continue
		}
		select {
		case <-stream.Context().Done():
			return stream.Context().Err()
		case <-wait:
		}
	}
}
func (s *server) Check(q *pb.CheckRequest, stream grpc.ServerStreamingServer[pb.Reading]) error {
	return s.check(stream.Context(), q, stream.Send)
}

func (s *server) Appearance(_ context.Context, q *pb.AppearanceRequest) (*pb.AppearanceSettings, error) {
	if q.Language != "" || q.Theme != "" || q.Mode != "" {
		if s.owner == "" || q.Owner != s.owner {
			return nil, status.Error(codes.PermissionDenied, "изменять оформление может только владелец окна")
		}
		s.settingsMu.Lock()
		defer s.settingsMu.Unlock()
	}
	if s.appearance == nil {
		return nil, status.Error(codes.Unimplemented, "оформление недоступно")
	}
	return s.appearance(q)
}

// Через stdout дочернего процесса окно получает адрес и ключ записи настроек.
func Serve(ctx context.Context, in io.Reader, out io.Writer, check CheckFunc, appearance AppearanceFunc) error {
	l, release, err := listen()
	if err != nil {
		return err
	}
	defer release()
	owner := rand.Text()
	srv := newGRPCServer(check, appearance, owner)
	if _, err = fmt.Fprintf(out, "%s\n%s\n", l.Addr().String(), owner); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() { _, _ = io.Copy(io.Discard, in); cancel() }()
	go func() { <-ctx.Done(); srv.Stop() }()
	return srv.Serve(l)
}

func newGRPCServer(check CheckFunc, appearance AppearanceFunc, owner string) *grpc.Server {
	srv := grpc.NewServer(grpc.MaxRecvMsgSize(128 << 10))
	service := newServer(check)
	service.appearance = appearance
	service.owner = owner
	pb.RegisterDesktopServer(srv, service)
	return srv
}

// ServeStdio соединяет Flutter с тем же сервером, что и MCP, без сетевого порта.
// Первые 32 байта stdin содержат ключ окна, затем в обе стороны идёт HTTP/2.
func ServeStdio(ctx context.Context, in io.Reader, out io.Writer, check CheckFunc, appearance AppearanceFunc) error {
	var key [32]byte
	if _, err := io.ReadFull(in, key[:]); err != nil {
		return err
	}
	l, release, err := listen()
	if err != nil {
		return err
	}
	defer release()
	srv := newGRPCServer(check, appearance, string(key[:]))
	defer srv.Stop()
	done := make(chan error, 3)
	go func() { done <- srv.Serve(l) }()
	conn, err := dial(ctx, l.Addr().String())
	if err != nil {
		return err
	}
	defer conn.Close()
	go func() { _, err := io.Copy(conn, in); done <- err }()
	go func() { _, err := io.Copy(out, conn); done <- err }()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return err
	}
}
