package netio

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync"
)

const outboundQueueSize = 64

var errOutboundQueueFull = errors.New("outbound queue full")

type peer struct {
	net.Conn

	mu      sync.Mutex
	stopped bool
	packets chan []byte
}

func newPeer(conn net.Conn) *peer {
	return &peer{
		Conn:    conn,
		packets: make(chan []byte, outboundQueueSize),
	}
}

func (p *peer) enqueue(packet []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.stopped {
		return net.ErrClosed
	}

	select {
	case p.packets <- packet:
		return nil
	default:
		p.stopLocked()
		return errOutboundQueueFull
	}
}

func (p *peer) stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stopLocked()
}

// Caller holds p.mu. Closing the socket wakes a blocked reader or writer.
func (p *peer) stopLocked() {
	if p.stopped {
		return
	}

	p.stopped = true
	close(p.packets)

	// A full queue can take this path from the simulation goroutine.
	// Keep socket shutdown off that goroutine as well.
	go func() {
		_ = p.Conn.Close()
	}()
}

func (p *peer) writeLoop() {
	defer p.stop()

	for packet := range p.packets {
		if err := writePacket(p.Conn, packet); err != nil {
			if !errors.Is(err, net.ErrClosed) {
				slog.Debug("Client write ended",
					"address", p.RemoteAddr(), "err", err)
			}
			return
		}
	}
}

func peerFor(conn net.Conn) (*peer, error) {
	p, ok := conn.(*peer)
	if !ok {
		return nil, fmt.Errorf("connection %T has no outbound queue", conn)
	}
	return p, nil
}

func Disconnect(conn net.Conn) error {
	p, err := peerFor(conn)
	if err != nil {
		return err
	}

	p.stop()
	return nil
}
