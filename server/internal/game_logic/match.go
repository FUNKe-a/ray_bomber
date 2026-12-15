package gamelogic

import (
	"iter"
	"math/rand"
	"net"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
	"google.golang.org/protobuf/proto"
)

const TickRateHz = 20

type MatchPlayer struct {
	ID       uint32
	spawn    *protocol.Cell
	position Position

	abilities PlayerAbilities

	MatchReady bool
	Eliminated bool
	lives      uint32
	hitBlasts  map[uint64]bool

	activeBombs   uint32
	lastRequestID uint64
	nextMoveTick  uint64
}

func (player *MatchPlayer) GetSpawn() *protocol.Cell {
	return &protocol.Cell{
		X: player.spawn.GetX(),
		Y: player.spawn.GetY(),
	}
}

// Mediator pattern: the match is a colleague of the game room. It reports
// when its round starts and ends, and never talks to the lobby or the
// network itself.
type MatchMediator interface {
	MatchStarted()
	RoundEnded()
}

type Match struct {
	id       uint64
	mediator MatchMediator // Optional: nil sends no notifications.
	Players  map[net.Conn]*MatchPlayer

	// This board contains only floor, walls, and crates.
	board  *protocol.Board
	rules  *protocol.RoundRules
	result *protocol.MatchEnded

	started    bool
	serverTick uint64

	bombs         map[uint64]*Bomb
	bombAt        map[Position]uint64
	blasts        map[Position]uint64
	bonuses       map[Position]protocol.Terrain
	bonusStrategy BonusStrategy
	nextBombID    uint64

	explosionStrategy  ExplosionStrategy
	lastSnapshot       []protocol.Terrain
	statsChanged       bool
	pendingDisconnects []*protocol.PlayerEliminated
}

func (m *Match) GetId() uint64 {
	return m.id
}

func (m *Match) GetBoard() *protocol.Board {
	board := proto.Clone(m.board).(*protocol.Board)
	width := int(board.GetWidth())

	for position, bonus := range m.bonuses {
		index := int(position.Y)*width + int(position.X)
		board.Cells[index] = bonus
	}

	for position := range m.bombAt {
		index := int(position.Y)*width + int(position.X)
		board.Cells[index] = protocol.Terrain_TERRAIN_BOMB
	}

	// Explosions take visual priority over bombs.
	for position, expiresAt := range m.blasts {
		if expiresAt <= m.serverTick {
			continue
		}

		index := int(position.Y)*width + int(position.X)
		board.Cells[index] = protocol.Terrain_TERRAIN_EXPLOSION
	}

	return board
}

func (m *Match) GetRules() *protocol.RoundRules {
	return proto.Clone(m.rules).(*protocol.RoundRules)
}

func (m *Match) SetMediator(mediator MatchMediator) {
	m.mediator = mediator
}

func (m *Match) Start() {
	m.started = true
	m.serverTick = 0

	if m.mediator != nil {
		m.mediator.MatchStarted()
	}
}

func (m *Match) GetServerTick() uint64 {
	return m.serverTick
}

func (m *Match) SetPlayerReady(
	conn net.Conn,
	roundID uint64,
) bool {
	if roundID != m.id {
		return false
	}

	player, exists := m.Players[conn]
	if !exists {
		return false
	}

	player.MatchReady = true
	return true
}

func (m *Match) AllPlayersReady() bool {
	if len(m.Players) == 0 {
		return false
	}

	for _, player := range m.Players {
		if !player.MatchReady {
			return false
		}
	}

	return true
}

func NewMatch(lobbyMembers iter.Seq[net.Conn], gameMap *GameMap) *Match {
	spawnPoints := gameMap.Spawns
	rand.Shuffle(len(spawnPoints), func(i, j int) {
		spawnPoints[i], spawnPoints[j] = spawnPoints[j], spawnPoints[i]
	})

	matchInstance := &Match{
		Players: make(map[net.Conn]*MatchPlayer),
		board:   gameMap.Board,

		rules: &protocol.RoundRules{
			TickRateHz:            TickRateHz,
			BombCapacity:          1,
			BombFuseTicks:         60,
			BlastDurationTicks:    10,
			BlastRange:            2,
			MovementIntervalTicks: 3,
			StartingLives:         3,
		},

		bombs:         make(map[uint64]*Bomb),
		bombAt:        make(map[Position]uint64),
		blasts:        make(map[Position]uint64),
		bonuses:       make(map[Position]protocol.Terrain),
		bonusStrategy: gameMap.Bonuses,
		nextBombID:    1,

		explosionStrategy: CrossBlastStrategy{},
	}

	i := 0

	for conn := range lobbyMembers {
		spawn := spawnPoints[i]

		matchInstance.Players[conn] = &MatchPlayer{
			lives:     matchInstance.rules.GetStartingLives(),
			hitBlasts: make(map[uint64]bool),
			spawn: &protocol.Cell{
				X: spawn.GetX(),
				Y: spawn.GetY(),
			},
			position: Position{
				X: spawn.GetX(),
				Y: spawn.GetY(),
			},
			abilities: NewBasePlayerAbilities(
				matchInstance.rules.GetBombCapacity(),
				matchInstance.rules.GetBlastRange(),
				matchInstance.rules.GetMovementIntervalTicks(),
			),
		}

		i++
	}

	matchInstance.lastSnapshot = append(
		[]protocol.Terrain(nil),
		matchInstance.board.Cells...,
	)

	return matchInstance
}

func (m *Match) PlayerExists(memberConn net.Conn) bool {
	if _, ok := m.Players[memberConn]; ok {
		return true
	}
	return false
}

func (m *Match) MovePlayer(
	conn net.Conn,
	step *protocol.Cell,
) (*protocol.Cell, protocol.RejectionReason) {
	player, exists := m.Players[conn]
	if !exists {
		return nil,
			protocol.RejectionReason_REJECTION_INVALID_REQUEST
	}

	if player.Eliminated || player.lives == 0 {
		return nil, protocol.RejectionReason_REJECTION_PLAYER_ELIMINATED
	}

	if m.serverTick < player.nextMoveTick {
		return nil,
			protocol.RejectionReason_REJECTION_MOVE_COOLDOWN
	}

	position := Position{
		X: player.position.X + step.GetX(),
		Y: player.position.Y + step.GetY(),
	}

	width := int32(m.board.GetWidth())
	height := int32(m.board.GetHeight())

	if position.X < 0 || position.X >= width ||
		position.Y < 0 || position.Y >= height {
		return nil,
			protocol.RejectionReason_REJECTION_TILE_BLOCKED
	}

	index := int(position.Y)*int(width) + int(position.X)

	if m.board.Cells[index] != protocol.Terrain_TERRAIN_FLOOR {
		return nil,
			protocol.RejectionReason_REJECTION_TILE_BLOCKED
	}

	if _, occupied := m.bombAt[position]; occupied {
		return nil,
			protocol.RejectionReason_REJECTION_TILE_BLOCKED
	}

	for _, other := range m.Players {
		if !other.Eliminated && other.position == position {
			return nil, protocol.RejectionReason_REJECTION_TILE_BLOCKED
		}
	}

	player.position = position
	m.collectBonus(player)
	m.applyBlastDamage(player)

	player.nextMoveTick =
		m.serverTick + uint64(player.abilities.GetMovementIntervalTicks())

	return &protocol.Cell{
		X: position.X,
		Y: position.Y,
	}, protocol.RejectionReason_REJECTION_UNSPECIFIED
}

func (m *Match) ValidateAction(
	conn net.Conn,
	roundID uint64,
	requestID uint64,
) protocol.RejectionReason {
	if !m.started {
		return protocol.RejectionReason_REJECTION_WRONG_PHASE
	}

	if roundID != m.id {
		return protocol.RejectionReason_REJECTION_STALE_ROUND
	}

	player, exists := m.Players[conn]
	if !exists {
		return protocol.RejectionReason_REJECTION_INVALID_REQUEST
	}

	if requestID == 0 || requestID <= player.lastRequestID {
		return protocol.RejectionReason_REJECTION_INVALID_REQUEST
	}

	// A rejected gameplay attempt also consumes its request ID.
	player.lastRequestID = requestID

	if player.Eliminated || player.lives == 0 {
		return protocol.RejectionReason_REJECTION_PLAYER_ELIMINATED
	}

	return protocol.RejectionReason_REJECTION_UNSPECIFIED
}
