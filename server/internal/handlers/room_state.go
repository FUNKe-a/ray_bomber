package handlers

import (
	"errors"
	"log/slog"
	"net"
	"time"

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

// Players join, toggle readiness, and the leader starts a round.
type lobbyState struct {
	baseState
}

func (*lobbyState) name() string { return "lobby" }

func (*lobbyState) join(room *Room, conn net.Conn, msg *protocol.JoinLobbyRequest) error {
	lobby := room.lobby
	if lobby.IsFull() {
		return netio.Disconnect(conn)
	}

	id, color, err := lobby.AddMember(conn, msg.Username)
	if err != nil {
		return err
	}

	// The new player receives everyone who joined before them.
	players := make([]*protocol.PlayerInfo, 0, len(lobby.Members)-1)
	for _, p := range lobby.Members {
		if p.GetId() != id {
			players = append(players, p)
		}
	}

	response := &protocol.Envelope{
		Payload: &protocol.Envelope_JoinLobbyResponse{
			JoinLobbyResponse: &protocol.JoinLobbyResponse{
				Id:       id,
				LeaderId: lobby.LeaderId(),
				Color:    color,
				Players:  players,
			},
		},
	}

	if err := netio.SendMessage(conn, response); err != nil {
		return err
	}

	return room.broadcastToLobby(&protocol.Envelope{
		Payload: &protocol.Envelope_PlayerEvent{
			PlayerEvent: &protocol.PlayerEvent{
				Id: id,
				EventType: &protocol.PlayerEvent_Joined{
					Joined: &protocol.PlayerJoined{
						Username: lobby.Members[conn].GetUsername(),
						Color:    color,
					},
				},
			},
		},
	})
}

func (*lobbyState) setReady(room *Room, conn net.Conn, msg *protocol.UpdateReadyState) error {
	player, exists := room.lobby.Members[conn]
	if !exists || msg == nil {
		return nil
	}

	player.IsReady = msg.IsReady

	return room.broadcastToLobby(&protocol.Envelope{
		Payload: &protocol.Envelope_PlayerEvent{
			PlayerEvent: &protocol.PlayerEvent{
				Id: player.GetId(),
				EventType: &protocol.PlayerEvent_Ready{
					Ready: &protocol.PlayerReady{
						IsReady: player.GetIsReady(),
					},
				},
			},
		},
	})
}

// Only the leader can start, with at least two players who are all ready.
func (*lobbyState) requestStart(room *Room, conn net.Conn) error {
	lobby := room.lobby
	if !lobby.IsLeader(conn) || len(lobby.Members) < 2 {
		return nil
	}

	for _, participant := range lobby.Members {
		if !participant.GetIsReady() {
			return nil
		}
	}

	match, err := lobby.StartMatch()
	if err != nil {
		return err
	}

	room.match.Match = match
	room.enter(&preparingState{deadline: time.Now().Add(preparationTimeout)})

	startErr := room.broadcastToLobby(&protocol.Envelope{
		Payload: &protocol.Envelope_GameStart{
			GameStart: &protocol.GameStart{
				RoundId: match.GetId(),
			},
		},
	})

	return errors.Join(startErr, room.match.sendMatchSetup())
}

// Clients load the map and confirm. The round starts once all are ready.
type preparingState struct {
	baseState
	deadline time.Time
}

func (*preparingState) name() string { return "preparing" }

func (*preparingState) matchReady(room *Room, conn net.Conn, msg *protocol.ClientMatchReady) error {
	if !room.match.allReadyAfter(conn, msg) {
		return nil
	}

	room.enter(&playingState{})
	return room.match.startMatch()
}

func (s *preparingState) disconnect(room *Room, conn net.Conn) error {
	// A player who leaves during preparation cancels the round.
	cancel := room.match.Match != nil && room.match.Match.PlayerExists(conn)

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

// The round is running: moves and bombs are accepted, and every tick
// resolves explosions until one player is left.
type playingState struct {
	baseState
}

func (*playingState) name() string { return "playing" }

func (*playingState) move(room *Room, conn net.Conn, msg *protocol.MoveRequest) error {
	return room.match.handleMoveRequest(conn, msg)
}

func (*playingState) placeBomb(room *Room, conn net.Conn, msg *protocol.PlaceBombRequest) error {
	return room.match.handlePlaceBombRequest(conn, msg)
}

func (*playingState) beginTick(room *Room) {
	room.match.Match.BeginTick()
}

func (*playingState) endTick(room *Room) error {
	err := room.match.finishTick()

	if room.match.Match.IsFinished() {
		room.enter(&finishedState{})
	}
	return err
}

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

	match := room.match.Match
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

