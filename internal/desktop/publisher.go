package desktop

import (
	"context"
	"net"
	"sync"
	"sync/atomic"
	"time"

	pb "github.com/Hecatoncheir/doctor/internal/desktop/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Ограниченная очередь отделяет выполнение MCP от скорости чтения в окне.
type Publisher struct {
	mu     sync.Mutex
	closed bool
	queue  chan *pb.Event
	lost   atomic.Bool
	cancel context.CancelFunc
	done   chan struct{}
}

func NewPublisher() *Publisher {
	ctx, cancel := context.WithCancel(context.Background())
	p := &Publisher{queue: make(chan *pb.Event, capacity), cancel: cancel, done: make(chan struct{})}
	go p.send(ctx)
	return p
}

func (p *Publisher) Emit(e *pb.Event) {
	if !available() {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	select {
	case p.queue <- e:
	default:
		p.lost.Store(true)
	}
}

func (p *Publisher) Close() {
	p.mu.Lock()
	if !p.closed {
		p.closed = true
		close(p.queue)
	}
	p.mu.Unlock()
	select {
	case <-p.done:
	case <-time.After(300 * time.Millisecond):
	}
	p.cancel()
	<-p.done
}

func (p *Publisher) send(ctx context.Context) {
	defer close(p.done)
	var conn *grpc.ClientConn
	defer func() {
		if conn != nil {
			conn.Close()
		}
	}()
	for e := range p.queue {
		if ctx.Err() != nil {
			return
		}
		if conn == nil {
			path, err := socketPath(false)
			if err != nil {
				continue
			}
			conn, err = grpc.NewClient("passthrough:///desktop", grpc.WithTransportCredentials(insecure.NewCredentials()),
				grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return dial(ctx, path) }))
			if err != nil {
				continue
			}
		}
		if err := p.publish(ctx, pb.NewDesktopClient(conn), e); err != nil {
			conn.Close()
			conn = nil
			p.lost.Store(true)
		}
	}
}

func (p *Publisher) publish(ctx context.Context, client pb.DesktopClient, e *pb.Event) error {
	deadline, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
	defer cancel()
	if p.lost.Swap(false) {
		gap := &pb.Event{Phase: pb.Event_GAP, Session: e.Session, Operation: e.Operation}
		if _, err := client.Publish(deadline, gap); err != nil {
			return err
		}
	}
	_, err := client.Publish(deadline, e)
	return err
}
