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

// Room is the Mediator for the lobby and the match, and the State context.
type Room struct {
	lobby 			*gamelogic.Lobby
	match 			*gamelogic.Match
	state 			roomState
	adminCommands	chan string
}

var (
	_ gamelogic.LobbyMediator = (*Room)(nil)
	_ gamelogic.MatchMediator = (*Room)(nil)
)

func NewRoom(mapDir string) (*Room, error) {
	room := &Room{
		state:		   &lobbyState{},
		adminCommands: make(chan string, 16),
	}
	room.lobby = gamelogic.NewLobby(room)

	if mapDir != "" {
		if err := room.lobby.LoadMapDirectory(mapDir); err != nil {
			return nil, err
		}
	}

	return room, nil
}

// SubmitAdminCommand sends a command to the room's main execution loop.
func (room *Room) SubmitAdminCommand(command string) {
	room.adminCommands <- command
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

	if room.lobby.IsEmpty() {
		room.match = nil
		room.enter(&lobbyState{})
	}
}

func (room *Room) LeaderChanged(leaderID uint32) {
	room.logSendError(room.announceLeader(leaderID))
}

func (room *Room) MatchStarted() {
	room.lobby.AdvanceMapRotation()
}

func (room *Room) RoundEnded() {
	room.enter(&finishedState{})
}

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

func (room *Room) logSendError(err error) {
	if err != nil {
		slog.Warn("Room broadcast failed", "err", err)
	}
}

func (room *Room) Run(messages <-chan netio.MsgWrapper) {
	ticker := time.NewTicker(time.Second / gamelogic.TickRateHz)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if !room.step(messages) {
				return
			}

		case command := <-room.adminCommands:
			expression, err := ParseAdminCommand(command)
			if err != nil {
				slog.Warn("Invalid admin command", "command", command, "err", err)
				continue
			}

			result := expression.Interpret(room)
			slog.Info("Admin command executed", "command", command, "result", result)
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
