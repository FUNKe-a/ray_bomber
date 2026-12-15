package handlers

import (
	"errors"
	"log/slog"
	"maps"
	"net"
	"time"

	gamelogic "github.com/FUNKe-a/ray_bomber/server/internal/game_logic"
	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
	netio "github.com/FUNKe-a/ray_bomber/server/internal/net_io"
)

const (
	maxMessagesPerFrame = 30
	preparationTimeout  = 15 * time.Second
)

// Room is the Mediator between its colleagues, the lobby and the match.
// They report events to the room and never call each other. The room is
// also the only part that talks to the network.
// The room is also the State pattern's context: it keeps the current
// phase and delegates every request and tick to it.
type Room struct {
	lobby *gamelogic.Lobby
	match *gamelogic.Match // Nil between rounds.
	state roomState
}

// The room implements both colleagues' mediator interfaces.
var (
	_ gamelogic.LobbyMediator = (*Room)(nil)
	_ gamelogic.MatchMediator = (*Room)(nil)
)

// Creates a room in the lobby phase. An empty mapDir uses the default arena.
func NewRoom(mapDir string) (*Room, error) {
	room := &Room{state: &lobbyState{}}
	room.lobby = gamelogic.NewLobby(room)

	if mapDir != "" {
		if err := room.lobby.LoadMapDirectory(mapDir); err != nil {
			return nil, err
		}
	}

	return room, nil
}

func (room *Room) current() roomState {
	return room.state
}

func (room *Room) enter(next roomState) {
	slog.Debug("Room state changed", "from", room.state.name(), "to", next.name())
	room.state = next
}

func (room *Room) isPlaying() bool {
	_, playing := room.state.(*playingState)
	return playing
}

// ---- Lobby colleague notifications ----

func (room *Room) MemberLeft(conn net.Conn, member *protocol.PlayerInfo) {
	if room.match != nil {
		room.match.RemovePlayer(conn)
	}

	left := &protocol.Envelope{
		Payload: &protocol.Envelope_PlayerEvent{
			PlayerEvent: &protocol.PlayerEvent{
				Id: member.GetId(),
				EventType: &protocol.PlayerEvent_Left{
					Left: &protocol.PlayerLeft{Reason: "Player disconnected"},
				},
			},
		},
	}
	room.logSendError(room.broadcastToLobby(left))

	// An empty room always goes back to the lobby.
	if room.lobby.IsEmpty() {
		room.match = nil
		room.enter(&lobbyState{})
	}
}

func (room *Room) LeaderChanged(leaderID uint32) {
	room.logSendError(room.announceLeader(leaderID))
}

// ---- Match colleague notifications ----

// A new round uses the next map in the rotation.
func (room *Room) MatchStarted() {
	room.lobby.AdvanceMapRotation()
}

// The results screen follows the round.
func (room *Room) RoundEnded() {
	room.enter(&finishedState{})
}

// ---- Coordination used by the states ----

// Discards the round and returns everyone to the lobby.
func (room *Room) backToLobby(reason protocol.LobbyResetReason) error {
	room.enter(&lobbyState{})

	if room.match == nil {
		return nil
	}

	roundID := room.match.GetId()
	room.match = nil
	room.lobby.ClearReadiness()

	reset := &protocol.Envelope{
		Payload: &protocol.Envelope_LobbyReset{
			LobbyReset: &protocol.LobbyReset{
				RoundId: roundID,
				Reason:  reason,
			},
		},
	}

	resetErr := room.broadcastToLobby(reset)

	var leaderErr error
	if leader := room.lobby.LeaderId(); leader != 0 {
		leaderErr = room.announceLeader(leader)
	}

	return errors.Join(resetErr, leaderErr)
}

func (room *Room) broadcastToLobby(envelope *protocol.Envelope) error {
	return netio.BroadcastMessage(maps.Keys(room.lobby.Members), envelope)
}

func (room *Room) broadcastToMatch(envelope *protocol.Envelope) error {
	return netio.BroadcastMessage(maps.Keys(room.match.Players), envelope)
}

func (room *Room) announceLeader(leaderID uint32) error {
	return room.broadcastToLobby(&protocol.Envelope{
		Payload: &protocol.Envelope_PlayerEvent{
			PlayerEvent: &protocol.PlayerEvent{
				Id: leaderID,
				EventType: &protocol.PlayerEvent_SetLeader{
					SetLeader: &protocol.PlayerSetLeader{},
				},
			},
		},
	})
}

// Notifications return nothing, so their send failures are logged here.
func (room *Room) logSendError(err error) {
	if err != nil {
		slog.Warn("Room broadcast failed", "err", err)
	}
}

// ---- Simulation loop ----

func (room *Room) Run(messages <-chan netio.MsgWrapper) {
	ticker := time.NewTicker(time.Second / gamelogic.TickRateHz)
	defer ticker.Stop()

	for range ticker.C {
		if !room.step(messages) {
			return
		}
	}
}

func (room *Room) step(messages <-chan netio.MsgWrapper) bool {
	room.state.beginTick(room)

	// Remember which state actually began a tick. A message below can
	// disconnect the last player or start a new round at tick zero.
	tickState := room.state

drain:
	for range maxMessagesPerFrame {
		select {
		case wrapper, open := <-messages:
			if !open {
				return false
			}

			wasPlaying := room.isPlaying()
			if err := room.handleMessage(wrapper); err != nil {
				slog.Warn("Handler failed", "err", err)
			}

			// StartMatch announces tick zero. Leave subsequent messages
			// in the channel until the new round begins tick one.
			if !wasPlaying && room.isPlaying() {
				break drain
			}

		default:
			break drain
		}
	}

	if room.state == tickState {
		if err := tickState.endTick(room); err != nil {
			slog.Warn("Simulation tick failed", "err", err)
		}
	}

	return true
}

func (room *Room) handleMessage(wrapper netio.MsgWrapper) error {
	state := room.state
	conn := wrapper.Conn

	if wrapper.Disconnected {
		return state.disconnect(room, conn)
	}

	if wrapper.Msg == nil {
		return nil
	}

	switch msg := wrapper.Msg.Payload.(type) {
	case *protocol.Envelope_JoinLobbyRequest:
		return state.join(room, conn, msg.JoinLobbyRequest)

	case *protocol.Envelope_UpdateReadyState:
		return state.setReady(room, conn, msg.UpdateReadyState)

	case *protocol.Envelope_GameStartRequest:
		return state.requestStart(room, conn)

	case *protocol.Envelope_ClientMatchReady:
		return state.matchReady(room, conn, msg.ClientMatchReady)

	case *protocol.Envelope_MoveRequest:
		return state.move(room, conn, msg.MoveRequest)

	case *protocol.Envelope_PlaceBombRequest:
		return state.placeBomb(room, conn, msg.PlaceBombRequest)

	case *protocol.Envelope_ReturnToLobbyRequest:
		return state.returnToLobby(room, conn, msg.ReturnToLobbyRequest)
	}

	return nil
}
