package handlers

import (
	"net"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

// The results screen: the leader can send everyone back to the lobby.
type finishedState struct {
	baseState
}

func (*finishedState) name() string { return "finished" }

func (*finishedState) returnToLobby(room *Room, conn net.Conn, msg *protocol.ReturnToLobbyRequest) error {
	if msg == nil {
		return nil
	}

	reject := func(reason protocol.RejectionReason) error {
		return rejectAction(conn, msg.GetRoundId(), msg.GetRequestId(), reason)
	}

	match := room.match
	if match == nil || !match.IsFinished() {
		return reject(protocol.RejectionReason_REJECTION_WRONG_PHASE)
	}

	reason := match.ValidateReturnRequest(conn, msg.GetRoundId(), msg.GetRequestId())
	if reason != protocol.RejectionReason_REJECTION_UNSPECIFIED {
		return reject(reason)
	}

	if !room.lobby.IsMember(conn) {
		return reject(protocol.RejectionReason_REJECTION_INVALID_REQUEST)
	}

	// Only the leader may end the results screen.
	if !room.lobby.IsLeader(conn) {
		return reject(protocol.RejectionReason_REJECTION_NOT_LEADER)
	}

	return room.backToLobby(protocol.LobbyResetReason_RESET_ROUND_FINISHED)
}
