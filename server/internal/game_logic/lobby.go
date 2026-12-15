package gamelogic

import (
	"errors"
	"maps"
	"net"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

const (
	tilePrefix uint32 = 19
)

var availableColors = []protocol.Color{
	protocol.Color_RED,
	protocol.Color_GREEN,
	protocol.Color_BLUE,
	protocol.Color_YELLOW,
}

// Mediator pattern: the lobby is a colleague. It reports membership
// changes to its mediator (the game room) and never talks to the match
// or the network itself.
type LobbyMediator interface {
	MemberLeft(conn net.Conn, member *protocol.PlayerInfo)
	LeaderChanged(leaderID uint32)
}

type Lobby struct {
	Members map[net.Conn]*protocol.PlayerInfo

	leaderId     uint32 // Zero means no leader.
	matchCounter uint64
	joinOrder    []net.Conn
	rotation     *mapRotation
	mediator     LobbyMediator // Optional: nil sends no notifications.
}

func NewLobby(mediator LobbyMediator) *Lobby {
	return &Lobby{mediator: mediator}
}

func (lob *Lobby) LeaderId() uint32 {
	return lob.leaderId
}

func (lob *Lobby) AddMember(p_conn net.Conn, username string) (uint32, protocol.Color, error) {
	if lob.Members == nil {
		lob.Members = make(map[net.Conn]*protocol.PlayerInfo)
	}

	if player, exists := lob.Members[p_conn]; exists {
		return player.GetId(), player.GetColor(), errors.New("LobbyMember has already been added to lob.")
	}

	for _, color := range availableColors {
		isTaken := false
		for _, player := range lob.Members {
			if player.GetColor() == color {
				isTaken = true
				break
			}
		}

		if !isTaken {
			playerID := tilePrefix + uint32(color)
			lob.Members[p_conn] = &protocol.PlayerInfo{
				Id:       playerID,
				Username: username,
				Color:    color,
				IsReady:  false,
			}

			lob.joinOrder = append(lob.joinOrder, p_conn)
			lob.updateLeader()

			return playerID, color, nil
		}
	}

	return 0, protocol.Color_UNKNOWN, errors.New("lobby is full")
}

func (lob *Lobby) RemoveMember(conn net.Conn) (*protocol.PlayerInfo, bool) {
	player, exists := lob.Members[conn]
	if !exists || player == nil {
		return nil, false
	}

	isLeader := player.GetId() == lob.leaderId

	delete(lob.Members, conn)

	for i, memberConn := range lob.joinOrder {
		if memberConn == conn {
			lob.joinOrder = append(
				lob.joinOrder[:i],
				lob.joinOrder[i+1:]...,
			)
			break
		}
	}

	if len(lob.Members) == 0 {
		lob.leaderId = 0
	} else if isLeader {
		lob.leaderId = 0
		lob.updateLeader()
	}

	if lob.mediator != nil {
		lob.mediator.MemberLeft(conn, player)
		if isLeader && lob.leaderId != 0 {
			lob.mediator.LeaderChanged(lob.leaderId)
		}
	}

	return player, isLeader
}

func (lob *Lobby) IsEmpty() bool {
	return len(lob.Members) == 0
}

func (lob *Lobby) IsMember(conn net.Conn) bool {
	_, exists := lob.Members[conn]
	return exists
}

func (lob *Lobby) IsLeader(conn net.Conn) bool {
	member, exists := lob.Members[conn]
	return exists && member.GetId() == lob.leaderId
}

// Every member must confirm readiness again before the next round.
func (lob *Lobby) ClearReadiness() {
	for _, member := range lob.Members {
		member.IsReady = false
	}
}

func (lob *Lobby) IsFull() bool {
	if len(lob.Members) >= 4 {
		return true
	}
	return false
}

func (lob *Lobby) updateLeader() {
	if lob.leaderId != 0 {
		return
	}

	for _, conn := range lob.joinOrder {
		if member, exists := lob.Members[conn]; exists {
			lob.leaderId = member.GetId()
			return
		}
	}
}

func (lob *Lobby) LoadMapDirectory(dir string) error {
	rotation, err := loadMapRotation(dir)
	if err != nil {
		return err
	}
	lob.rotation = rotation
	return nil
}

func (lob *Lobby) AdvanceMapRotation() {
	if lob.rotation != nil {
		lob.rotation.advance()
	}
}

func (lob *Lobby) StartMatch() (*Match, error) {
	var builder MapBuilder
	if lob.rotation != nil {
		builder = lob.rotation.currentBuilder()
	} else {
		builder = &defaultMapBuilder{}
	}

	gameMap, err := NewMapDirector(builder).Construct()
	if err != nil {
		return nil, err
	}

	match := NewMatch(maps.Keys(lob.Members), gameMap)
	lob.matchCounter++
	match.id = lob.matchCounter

	for conn, member := range lob.Members {
		match.Players[conn].ID = member.GetId()
	}

	return match, nil
}
