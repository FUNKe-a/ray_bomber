package handlers

import (
	"net"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
	netio "github.com/FUNKe-a/ray_bomber/server/internal/net_io"
)

// State pattern: the room's phase decides how each request is handled.
// The Room is the context and delegates every request to its current
// state. A state changes the phase by calling room.enter.
type roomState interface {
	name() string

	join(room *Room, conn net.Conn, msg *protocol.JoinLobbyRequest) error
	setReady(room *Room, conn net.Conn, msg *protocol.UpdateReadyState) error
	requestStart(room *Room, conn net.Conn) error
	matchReady(room *Room, conn net.Conn, msg *protocol.ClientMatchReady) error
	move(room *Room, conn net.Conn, msg *protocol.MoveRequest) error
	placeBomb(room *Room, conn net.Conn, msg *protocol.PlaceBombRequest) error
	returnToLobby(room *Room, conn net.Conn, msg *protocol.ReturnToLobbyRequest) error
	disconnect(room *Room, conn net.Conn) error

	// Called before and after the messages of one simulation tick.
	beginTick(room *Room)
	endTick(room *Room) error
}

// Default behaviour for requests that are not valid in the current phase.
// Each concrete state embeds it and overrides only what it allows.
type baseState struct{}

func (baseState) join(_ *Room, conn net.Conn, _ *protocol.JoinLobbyRequest) error {
	// Players can only join between rounds.
	return netio.Disconnect(conn)
}

func (baseState) setReady(*Room, net.Conn, *protocol.UpdateReadyState) error {
	return nil
}

func (baseState) requestStart(*Room, net.Conn) error {
	return nil
}

func (baseState) matchReady(*Room, net.Conn, *protocol.ClientMatchReady) error {
	return nil
}

func (baseState) move(_ *Room, conn net.Conn, msg *protocol.MoveRequest) error {
	if msg == nil {
		return nil
	}
	return rejectAction(conn, msg.GetRoundId(), msg.GetRequestId(),
		protocol.RejectionReason_REJECTION_WRONG_PHASE)
}

func (baseState) placeBomb(_ *Room, conn net.Conn, msg *protocol.PlaceBombRequest) error {
	if msg == nil {
		return nil
	}
	return rejectAction(conn, msg.GetRoundId(), msg.GetRequestId(),
		protocol.RejectionReason_REJECTION_WRONG_PHASE)
}

func (baseState) returnToLobby(_ *Room, conn net.Conn, msg *protocol.ReturnToLobbyRequest) error {
	if msg == nil {
		return nil
	}
	return rejectAction(conn, msg.GetRoundId(), msg.GetRequestId(),
		protocol.RejectionReason_REJECTION_WRONG_PHASE)
}

func (baseState) disconnect(room *Room, conn net.Conn) error {
	// The lobby notifies the room, which updates the match.
	room.lobby.RemoveMember(conn)
	return nil
}

func (baseState) beginTick(*Room) {}

func (baseState) endTick(*Room) error {
	return nil
}

func rejectAction(
	conn net.Conn,
	roundID uint64,
	requestID uint64,
	reason protocol.RejectionReason,
) error {
	return netio.SendMessage(conn, &protocol.Envelope{
		Payload: &protocol.Envelope_ActionRejected{
			ActionRejected: &protocol.ActionRejected{
				RoundId:   roundID,
				RequestId: requestID,
				Reason:    reason,
			},
		},
	})
}
