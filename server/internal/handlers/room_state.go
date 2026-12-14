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
// The simulation is the context and delegates every request to its
// current state. A state changes the phase by calling sim.enter.
type roomState interface {
	name() string

	join(sim *simulation, conn net.Conn, msg *protocol.JoinLobbyRequest) error
	setReady(sim *simulation, conn net.Conn, msg *protocol.UpdateReadyState) error
	requestStart(sim *simulation, conn net.Conn) error
	matchReady(sim *simulation, conn net.Conn, msg *protocol.ClientMatchReady) error
	move(sim *simulation, conn net.Conn, msg *protocol.MoveRequest) error
	placeBomb(sim *simulation, conn net.Conn, msg *protocol.PlaceBombRequest) error
	returnToLobby(sim *simulation, conn net.Conn, msg *protocol.ReturnToLobbyRequest) error
	disconnect(sim *simulation, conn net.Conn) error

	// Called before and after the messages of one simulation tick.
	beginTick(sim *simulation)
	endTick(sim *simulation) error
}

// Default behaviour for requests that are not valid in the current phase.
// Each concrete state embeds it and overrides only what it allows.
type baseState struct{}

func (baseState) join(_ *simulation, conn net.Conn, _ *protocol.JoinLobbyRequest) error {
	// Players can only join between rounds.
	return netio.Disconnect(conn)
}

func (baseState) setReady(*simulation, net.Conn, *protocol.UpdateReadyState) error {
	return nil
}

func (baseState) requestStart(*simulation, net.Conn) error {
	return nil
}

func (baseState) matchReady(*simulation, net.Conn, *protocol.ClientMatchReady) error {
	return nil
}

func (baseState) move(_ *simulation, conn net.Conn, msg *protocol.MoveRequest) error {
	if msg == nil {
		return nil
	}
	return rejectAction(conn, msg.GetRoundId(), msg.GetRequestId(),
		protocol.RejectionReason_REJECTION_WRONG_PHASE)
}

func (baseState) placeBomb(_ *simulation, conn net.Conn, msg *protocol.PlaceBombRequest) error {
	if msg == nil {
		return nil
	}
	return rejectAction(conn, msg.GetRoundId(), msg.GetRequestId(),
		protocol.RejectionReason_REJECTION_WRONG_PHASE)
}

func (baseState) returnToLobby(_ *simulation, conn net.Conn, msg *protocol.ReturnToLobbyRequest) error {
	if msg == nil {
		return nil
	}
	return rejectAction(conn, msg.GetRoundId(), msg.GetRequestId(),
		protocol.RejectionReason_REJECTION_WRONG_PHASE)
}

func (baseState) disconnect(sim *simulation, conn net.Conn) error {
	return sim.removeConnection(conn)
}

func (baseState) beginTick(*simulation) {}

func (baseState) endTick(*simulation) error {
	return nil
}

// Players join, toggle readiness, and the leader starts a round.
type lobbyState struct {
	baseState
}

func (*lobbyState) name() string { return "lobby" }

func (*lobbyState) join(_ *simulation, conn net.Conn, msg *protocol.JoinLobbyRequest) error {
	return handleJoinLobbyRequest(conn, msg)
}

func (*lobbyState) setReady(_ *simulation, conn net.Conn, msg *protocol.UpdateReadyState) error {
	return handleUpdateReadyState(conn, msg)
}

func (*lobbyState) requestStart(sim *simulation, conn net.Conn) error {
	next, err := handleGameStartRequest(conn)
	if next == nil {
		return err
	}

	sim.match.Match = next
	sim.enter(&preparingState{deadline: time.Now().Add(preparationTimeout)})

	return errors.Join(err, sim.match.sendMatchSetup())
}

// Clients load the map and confirm. The round starts once all are ready.
type preparingState struct {
	baseState
	deadline time.Time
}

func (*preparingState) name() string { return "preparing" }

func (*preparingState) matchReady(sim *simulation, conn net.Conn, msg *protocol.ClientMatchReady) error {
	if !sim.match.allReadyAfter(conn, msg) {
		return nil
	}

	sim.enter(&playingState{})
	return sim.match.startMatch()
}

func (s *preparingState) disconnect(sim *simulation, conn net.Conn) error {
	// A player who leaves during preparation cancels the round.
	cancel := sim.match.Match != nil && sim.match.Match.PlayerExists(conn)

	err := s.baseState.disconnect(sim, conn)
	if cancel && sim.state == s {
		err = errors.Join(err, sim.backToLobby(
			protocol.LobbyResetReason_RESET_PREPARATION_DISCONNECT,
		))
	}
	return err
}

func (s *preparingState) beginTick(sim *simulation) {
	if time.Now().Before(s.deadline) {
		return
	}

	if err := sim.backToLobby(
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

func (*playingState) move(sim *simulation, conn net.Conn, msg *protocol.MoveRequest) error {
	return sim.match.handleMoveRequest(conn, msg)
}

func (*playingState) placeBomb(sim *simulation, conn net.Conn, msg *protocol.PlaceBombRequest) error {
	return sim.match.handlePlaceBombRequest(conn, msg)
}

func (*playingState) beginTick(sim *simulation) {
	sim.match.Match.BeginTick()
}

func (*playingState) endTick(sim *simulation) error {
	err := sim.match.finishTick()

	if sim.match.Match.IsFinished() {
		sim.enter(&finishedState{})
	}
	return err
}

// The results screen: the leader can send everyone back to the lobby.
type finishedState struct {
	baseState
}

func (*finishedState) name() string { return "finished" }

func (*finishedState) returnToLobby(sim *simulation, conn net.Conn, msg *protocol.ReturnToLobbyRequest) error {
	if msg == nil {
		return nil
	}

	reason := sim.match.validateReturnToLobby(conn, msg)
	if reason != protocol.RejectionReason_REJECTION_UNSPECIFIED {
		return rejectAction(conn, msg.GetRoundId(), msg.GetRequestId(), reason)
	}

	return sim.backToLobby(protocol.LobbyResetReason_RESET_ROUND_FINISHED)
}

