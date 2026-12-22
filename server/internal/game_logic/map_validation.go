package gamelogic

import (
	"fmt"
	"slices"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

const maxOpeningBlastRange = 3

// Chain of Responsibility: each check rejects the map or passes it on.
type MapCheck interface {
	SetNext(next MapCheck) MapCheck
	Check(m *GameMap) error
}

type baseMapCheck struct {
	next MapCheck
}

func (b *baseMapCheck) SetNext(next MapCheck) MapCheck {
	b.next = next
	return next
}

func (b *baseMapCheck) passOn(m *GameMap) error {
	if b.next == nil {
		return nil
	}
	return b.next.Check(m)
}

func validateGameMap(m *GameMap) error {
	chain := &BoardSizeCheck{}
	chain.SetNext(&BorderCheck{}).
		SetNext(&SpawnCountCheck{}).
		SetNext(&SpawnTileCheck{}).
		SetNext(&ConnectivityCheck{}).
		SetNext(&OpeningEscapeCheck{})

	return chain.Check(m)
}

// Must come before checks that read the board cells.
type BoardSizeCheck struct{ baseMapCheck }

func (c *BoardSizeCheck) Check(m *GameMap) error {
	if m == nil || m.Board == nil {
		return fmt.Errorf("missing board")
	}

	board := m.Board
	if board.Width != mapWidth || board.Height != mapHeight ||
		len(board.Cells) != mapWidth*mapHeight {
		return fmt.Errorf("expected a %d by %d board", mapWidth, mapHeight)
	}
	return c.passOn(m)
}

// Must come before the searches, which never leave the border.
type BorderCheck struct{ baseMapCheck }

func (c *BorderCheck) Check(m *GameMap) error {
	for i, tile := range m.Board.Cells {
		x, y := i%mapWidth, i/mapWidth
		border := x == 0 || y == 0 || x == mapWidth-1 || y == mapHeight-1
		if border && tile != protocol.Terrain_TERRAIN_WALL {
			return fmt.Errorf("row %d, column %d: border must be a wall", y+1, x+1)
		}
	}
	return c.passOn(m)
}

type SpawnCountCheck struct{ baseMapCheck }

func (c *SpawnCountCheck) Check(m *GameMap) error {
	if len(m.Spawns) != 4 {
		return fmt.Errorf("got %d spawn points, want 4 (P)", len(m.Spawns))
	}
	return c.passOn(m)
}

// Must come before checks that read the board at the spawns.
type SpawnTileCheck struct{ baseMapCheck }

func (c *SpawnTileCheck) Check(m *GameMap) error {
	var starts []int
	for _, spawn := range m.Spawns {
		if spawn == nil || spawn.X <= 0 || spawn.X >= mapWidth-1 ||
			spawn.Y <= 0 || spawn.Y >= mapHeight-1 {
			return fmt.Errorf("spawn outside the board interior")
		}

		i := spawnIndex(spawn)
		if m.Board.Cells[i] != protocol.Terrain_TERRAIN_FLOOR || slices.Contains(starts, i) {
			return fmt.Errorf("row %d, column %d: blocked or duplicate spawn", spawn.Y+1, spawn.X+1)
		}
		starts = append(starts, i)
	}
	return c.passOn(m)
}

type ConnectivityCheck struct{ baseMapCheck }

func (c *ConnectivityCheck) Check(m *GameMap) error {
	connected := reachableTiles(m.Board, spawnIndex(m.Spawns[0]), true)
	for _, spawn := range m.Spawns {
		if !slices.Contains(connected, spawnIndex(spawn)) {
			return fmt.Errorf("row %d, column %d: walls isolate this spawn", spawn.Y+1, spawn.X+1)
		}
	}
	return c.passOn(m)
}

type OpeningEscapeCheck struct{ baseMapCheck }

func (c *OpeningEscapeCheck) Check(m *GameMap) error {
	for _, spawn := range m.Spawns {
		if !canEscapeOpeningBomb(m.Board, spawnIndex(spawn)) {
			return fmt.Errorf("row %d, column %d: no escape from opening bomb", spawn.Y+1, spawn.X+1)
		}
	}
	return c.passOn(m)
}

func spawnIndex(spawn *protocol.Cell) int {
	return int(spawn.Y)*mapWidth + int(spawn.X)
}

func canEscapeOpeningBomb(board *protocol.Board, start int) bool {
	// Before placing a bomb, the player can walk to any floor tile
	// connected to their spawn.
	floor := reachableTiles(board, start, false)
	view := explosionView{board: board}
	strategy := CrossBlastStrategy{}

	for _, bombTile := range floor {
		bombPos := Position{
			X: int32(bombTile % mapWidth),
			Y: int32(bombTile / mapWidth),
		}
		blast := strategy.Calculate(view, bombPos, maxOpeningBlastRange)

		for _, escapeTile := range floor {
			escapePos := Position{
				X: int32(escapeTile % mapWidth),
				Y: int32(escapeTile / mapWidth),
			}
			if !slices.Contains(blast, escapePos) {
				return true
			}
		}
	}
	return false
}

// The caller has checked the solid border, so every visited tile is interior.
func reachableTiles(board *protocol.Board, start int, allowCrates bool) []int {
	var seen [mapWidth * mapHeight]bool
	queue := []int{start}
	seen[start] = true

	for head := 0; head < len(queue); head++ {
		i := queue[head]
		for _, next := range [...]int{i - mapWidth, i + mapWidth, i - 1, i + 1} {
			if seen[next] {
				continue
			}

			tile := board.Cells[next]
			if tile == protocol.Terrain_TERRAIN_FLOOR ||
				(allowCrates && tile == protocol.Terrain_TERRAIN_CRATE) {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	return queue
}
