package handlers

import (
	"errors"
	"net"
	"time"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
	netio "github.com/FUNKe-a/ray_bomber/server/internal/net_io"
)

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

	match.SetMediator(room)
	room.match = match
	room.enter(&preparingState{deadline: time.Now().Add(preparationTimeout)})

	startErr := room.broadcastToLobby(&protocol.Envelope{
		Payload: &protocol.Envelope_GameStart{
			GameStart: &protocol.GameStart{
				RoundId: match.GetId(),
			},
		},
	})

	return errors.Join(startErr, sendMatchSetup(room))
}

// Sends every player the board, rules and spawn points to load.
func sendMatchSetup(room *Room) error {
	match := room.match

	spawns := make([]*protocol.PlayerSpawnInfo, 0, len(match.Players))
	for _, participant := range match.Players {
		spawns = append(spawns, &protocol.PlayerSpawnInfo{
			PlayerId: participant.ID,
			Pos:      participant.GetSpawn(),
		})
	}

	return room.broadcastToMatch(&protocol.Envelope{
		Payload: &protocol.Envelope_MatchSetup{
			MatchSetup: &protocol.MatchSetup{
				RoundId: match.GetId(),
				Board:   match.GetBoard(),
				Rules:   match.GetRules(),
				Spawns:  spawns,
			},
		},
	})
}
