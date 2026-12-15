package handlers

import (
	"errors"
	"log/slog"
	"net"
	"time"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

// Clients load the map and confirm. The round starts once all are ready.
type preparingState struct {
	baseState
	deadline time.Time
}

func (*preparingState) name() string { return "preparing" }

func (*preparingState) matchReady(room *Room, conn net.Conn, msg *protocol.ClientMatchReady) error {
	match := room.match
	if msg == nil ||
		!match.SetPlayerReady(conn, msg.GetRoundId()) ||
		!match.AllPlayersReady() {
		return nil
	}

	room.enter(&playingState{})
	match.Start() // Notifies the room, which advances the map rotation.

	return room.broadcastToMatch(&protocol.Envelope{
		Payload: &protocol.Envelope_StartMatch{
			StartMatch: &protocol.StartMatch{
				RoundId:    match.GetId(),
				ServerTick: 0,
			},
		},
	})
}

func (s *preparingState) disconnect(room *Room, conn net.Conn) error {
	// A player who leaves during preparation cancels the round.
	cancel := room.match != nil && room.match.PlayerExists(conn)

	err := s.baseState.disconnect(room, conn)
	if cancel && room.state == s {
		err = errors.Join(err, room.backToLobby(
			protocol.LobbyResetReason_RESET_PREPARATION_DISCONNECT,
		))
	}
	return err
}

func (s *preparingState) beginTick(room *Room) {
	if time.Now().Before(s.deadline) {
		return
	}

	if err := room.backToLobby(
		protocol.LobbyResetReason_RESET_PREPARATION_TIMEOUT,
	); err != nil {
		slog.Warn("Preparation reset failed", "err", err)
	}
}
