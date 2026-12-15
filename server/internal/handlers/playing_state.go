package handlers

import (
	"errors"
	"net"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

// The round is running: moves and bombs are accepted, and every tick
// resolves explosions until one player is left.
type playingState struct {
	baseState
}

func (*playingState) name() string { return "playing" }

// Checks shared by every gameplay request.
func (*playingState) validate(
	room *Room,
	conn net.Conn,
	roundID uint64,
	requestID uint64,
) protocol.RejectionReason {
	if !room.lobby.IsMember(conn) {
		return protocol.RejectionReason_REJECTION_INVALID_REQUEST
	}

	return room.match.ValidateAction(conn, roundID, requestID)
}

func (s *playingState) move(room *Room, conn net.Conn, msg *protocol.MoveRequest) error {
	if msg == nil {
		return nil
	}

	reject := func(reason protocol.RejectionReason) error {
		return rejectAction(conn, msg.GetRoundId(), msg.GetRequestId(), reason)
	}

	reason := s.validate(room, conn, msg.GetRoundId(), msg.GetRequestId())
	if reason != protocol.RejectionReason_REJECTION_UNSPECIFIED {
		return reject(reason)
	}

	step := &protocol.Cell{}

	switch msg.GetDirection() {
	case protocol.MoveRequest_UP:
		step.Y = -1
	case protocol.MoveRequest_RIGHT:
		step.X = 1
	case protocol.MoveRequest_DOWN:
		step.Y = 1
	case protocol.MoveRequest_LEFT:
		step.X = -1
	default:
		return reject(protocol.RejectionReason_REJECTION_INVALID_REQUEST)
	}

	match := room.match

	position, reason := match.MovePlayer(conn, step)
	if reason != protocol.RejectionReason_REJECTION_UNSPECIFIED {
		return reject(reason)
	}

	return room.broadcastToMatch(&protocol.Envelope{
		Payload: &protocol.Envelope_PlayerMovement{
			PlayerMovement: &protocol.PlayerMovement{
				Id:         match.Players[conn].ID,
				Pos:        position,
				RoundId:    match.GetId(),
				ServerTick: match.GetServerTick(),
				RequestId:  msg.GetRequestId(),
			},
		},
	})
}

func (s *playingState) placeBomb(room *Room, conn net.Conn, msg *protocol.PlaceBombRequest) error {
	if msg == nil {
		return nil
	}

	reason := s.validate(room, conn, msg.GetRoundId(), msg.GetRequestId())

	if reason == protocol.RejectionReason_REJECTION_UNSPECIFIED {
		_, reason = room.match.PlaceBomb(conn, room.match.Players[conn].ID)
	}

	if reason != protocol.RejectionReason_REJECTION_UNSPECIFIED {
		return rejectAction(conn, msg.GetRoundId(), msg.GetRequestId(), reason)
	}

	// The next simulation tick publishes the confirmed board.
	return nil
}

func (*playingState) beginTick(room *Room) {
	room.match.BeginTick()
}

// Resolves the tick, then publishes the board, eliminations and result.
// A finished round notifies the room, which enters the finished state.
func (*playingState) endTick(room *Room) error {
	match := room.match

	match.ResolveBombs()
	step := match.ResolveRoundStep()

	var sendErrors []error

	// Publish the final board before eliminations and results.
	if snapshot := match.TakeWorldSnapshot(); snapshot != nil {
		sendErrors = append(sendErrors, room.broadcastToMatch(&protocol.Envelope{
			Payload: &protocol.Envelope_WorldSnapshot{WorldSnapshot: snapshot},
		}))
	}

	for _, elimination := range step.Eliminations {
		sendErrors = append(sendErrors, room.broadcastToMatch(&protocol.Envelope{
			Payload: &protocol.Envelope_PlayerEliminated{PlayerEliminated: elimination},
		}))
	}

	if step.Result != nil {
		sendErrors = append(sendErrors, room.broadcastToMatch(&protocol.Envelope{
			Payload: &protocol.Envelope_MatchEnded{MatchEnded: step.Result},
		}))
	}

	return errors.Join(sendErrors...)
}
