package netio

import (
	"log/slog"
	"net"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

type MsgWrapper struct {
	Conn         net.Conn
	Msg          *protocol.Envelope
	Disconnected bool
}

func ServeConnection(conn net.Conn, messages chan<- MsgWrapper) {
	p := newPeer(conn)
	go p.writeLoop()

	defer func() {
		p.stop()
		messages <- MsgWrapper{Conn: p, Disconnected: true}
	}()

	for {
		var envelope protocol.Envelope

		if err := GetMessage(conn, &envelope); err != nil {
			slog.Debug("Connection ended", "err", err)
			return
		}

		messages <- MsgWrapper{Conn: p, Msg: &envelope}
	}
}
