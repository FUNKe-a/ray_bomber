package handlers

import (
	"log/slog"
	"net"
	"time"

	gamelogic "github.com/FUNKe-a/ray_bomber/server/internal/game_logic"
	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
	netio "github.com/FUNKe-a/ray_bomber/server/internal/net_io"
)

var lobby = gamelogic.GetLobby()

const (
	maxMessagesPerFrame = 30
	preparationTimeout  = 15 * time.Second
)

// The State pattern's context. It owns the current room state and
// delegates every request and tick to it.
type simulation struct {
	match matchHandler
	state roomState
}

// A zero simulation starts in the lobby.
func (sim *simulation) current() roomState {
	if sim.state == nil {
		sim.state = &lobbyState{}
	}
	return sim.state
}

func (sim *simulation) enter(next roomState) {
	slog.Debug("Room state changed", "from", sim.current().name(), "to", next.name())
	sim.state = next
}

func (sim *simulation) isPlaying() bool {
	_, playing := sim.current().(*playingState)
	return playing
}

func RunSimulation(messages <-chan netio.MsgWrapper) {
	ticker := time.NewTicker(time.Second / gamelogic.TickRateHz)
	defer ticker.Stop()

	var sim simulation

	for range ticker.C {
		if !sim.step(messages) {
			return
		}
	}
}

func (sim *simulation) step(messages <-chan netio.MsgWrapper) bool {
	sim.current().beginTick(sim)

	// Remember which state actually began a tick. A message below can
	// disconnect the last player or start a new round at tick zero.
	tickState := sim.current()

drain:
	for range maxMessagesPerFrame {
		select {
		case wrapper, open := <-messages:
			if !open {
				return false
			}

			wasPlaying := sim.isPlaying()
			if err := sim.handleMessage(wrapper); err != nil {
				slog.Warn("Handler failed", "err", err)
			}

			// StartMatch announces tick zero. Leave subsequent messages
			// in the channel until the new round begins tick one.
			if !wasPlaying && sim.isPlaying() {
				break drain
			}

		default:
			break drain
		}
	}

	if sim.current() == tickState {
		if err := tickState.endTick(sim); err != nil {
			slog.Warn("Simulation tick failed", "err", err)
		}
	}

	return true
}

func (sim *simulation) handleMessage(wrapper netio.MsgWrapper) error {
	state := sim.current()
	conn := wrapper.Conn

	if wrapper.Disconnected {
		return state.disconnect(sim, conn)
	}

	if wrapper.Msg == nil {
		return nil
	}

	switch msg := wrapper.Msg.Payload.(type) {
	case *protocol.Envelope_JoinLobbyRequest:
		return state.join(sim, conn, msg.JoinLobbyRequest)

	case *protocol.Envelope_UpdateReadyState:
		return state.setReady(sim, conn, msg.UpdateReadyState)

	case *protocol.Envelope_GameStartRequest:
		return state.requestStart(sim, conn)

	case *protocol.Envelope_ClientMatchReady:
		return state.matchReady(sim, conn, msg.ClientMatchReady)

	case *protocol.Envelope_MoveRequest:
		return state.move(sim, conn, msg.MoveRequest)

	case *protocol.Envelope_PlaceBombRequest:
		return state.placeBomb(sim, conn, msg.PlaceBombRequest)

	case *protocol.Envelope_ReturnToLobbyRequest:
		return state.returnToLobby(sim, conn, msg.ReturnToLobbyRequest)
	}

	return nil
}

// Shared by every state. An empty room always goes back to the lobby.
func (sim *simulation) removeConnection(conn net.Conn) error {
	if sim.match.Match != nil {
		sim.match.Match.RemovePlayer(conn)
	}

	err := handlePlayerDisconnect(conn)

	if len(lobby.Members) == 0 {
		sim.match.Match = nil
		sim.enter(&lobbyState{})
	}

	return err
}

// Discards the round and returns everyone to the lobby.
func (sim *simulation) backToLobby(reason protocol.LobbyResetReason) error {
	sim.enter(&lobbyState{})
	return sim.match.resetToLobby(reason)
}

