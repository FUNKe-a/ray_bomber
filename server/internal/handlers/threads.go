package handlers

import (
	"errors"
	"log/slog"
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

type simulation struct {
	match     matchHandler
	prepareBy time.Time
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
	if lobby.Phase == gamelogic.PhasePreparing &&
		!sim.prepareBy.IsZero() &&
		!time.Now().Before(sim.prepareBy) {
		sim.prepareBy = time.Time{}

		if err := sim.match.cancelPreparation(
			protocol.LobbyResetReason_RESET_PREPARATION_TIMEOUT,
		); err != nil {
			slog.Warn("Preparation reset failed", "err", err)
		}
	}

	// Remember which round actually began a tick. A message below can
	// disconnect the last player or start a new round at tick zero.
	playing := sim.match.Match
	if lobby.Phase == gamelogic.PhasePlaying && playing != nil {
		playing.BeginTick()
	} else {
		playing = nil
	}

drain:
	for range maxMessagesPerFrame {
		select {
		case wrapper, open := <-messages:
			if !open {
				return false
			}

			before := lobby.Phase
			if err := sim.handleMessage(wrapper); err != nil {
				slog.Warn("Handler failed", "err", err)
			}

			// StartMatch announces tick zero. Leave subsequent messages
			// in the channel until the new round begins tick one.
			if before != gamelogic.PhasePlaying &&
				lobby.Phase == gamelogic.PhasePlaying {
				break drain
			}

		default:
			break drain
		}
	}

	if playing != nil &&
		sim.match.Match == playing &&
		lobby.Phase == gamelogic.PhasePlaying {
		if err := sim.match.finishTick(); err != nil {
			slog.Warn("Simulation tick failed", "err", err)
		}
	}

	return true
}

func (sim *simulation) handleMessage(wrapper netio.MsgWrapper) error {
	if wrapper.Disconnected {
		return sim.handleDisconnect(wrapper)
	}

	if wrapper.Msg == nil {
		return nil
	}

	conn := wrapper.Conn

	switch msg := wrapper.Msg.Payload.(type) {
	case *protocol.Envelope_JoinLobbyRequest:
		return handleJoinLobbyRequest(conn, msg.JoinLobbyRequest)

	case *protocol.Envelope_UpdateReadyState:
		return handleUpdateReadyState(conn, msg.UpdateReadyState)

	case *protocol.Envelope_GameStartRequest:
		next, err := handleGameStartRequest(conn)
		if next == nil {
			return err
		}

		sim.match.Match = next
		setupErr := sim.match.sendMatchSetup()
		sim.prepareBy = time.Now().Add(preparationTimeout)
		return errors.Join(err, setupErr)

	case *protocol.Envelope_ClientMatchReady:
		err := sim.match.handleClientMatchReady(conn, msg.ClientMatchReady)
		if lobby.Phase == gamelogic.PhasePlaying {
			sim.prepareBy = time.Time{}
		}
		return err

	case *protocol.Envelope_MoveRequest:
		return sim.match.handleMoveRequest(conn, msg.MoveRequest)

	case *protocol.Envelope_PlaceBombRequest:
		return sim.match.handlePlaceBombRequest(conn, msg.PlaceBombRequest)

	case *protocol.Envelope_ReturnToLobbyRequest:
		return sim.match.handleReturnToLobbyRequest(conn, msg.ReturnToLobbyRequest)
	}

	return nil
}

func (sim *simulation) handleDisconnect(wrapper netio.MsgWrapper) error {
	conn := wrapper.Conn
	match := sim.match.Match

	cancelPreparation := match != nil &&
		lobby.Phase == gamelogic.PhasePreparing &&
		match.PlayerExists(conn)

	if match != nil {
		match.RemovePlayer(conn)
	}

	err := handlePlayerDisconnect(conn)

	if cancelPreparation {
		sim.prepareBy = time.Time{}
		err = errors.Join(err, sim.match.cancelPreparation(
			protocol.LobbyResetReason_RESET_PREPARATION_DISCONNECT,
		))
	}

	if len(lobby.Members) == 0 {
		sim.prepareBy = time.Time{}
		sim.match.Match = nil
	}

	return err
}
