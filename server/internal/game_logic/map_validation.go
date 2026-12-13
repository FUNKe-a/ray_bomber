package gamelogic

import (
	"fmt"
	"slices"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

const maxOpeningBlastRange = 3

func validateGameMap(m *GameMap) error {
	if m == nil || m.Board == nil {
		return fmt.Errorf("missing board")
	}

	board := m.Board
	if board.Width != mapWidth || board.Height != mapHeight ||
		len(board.Cells) != mapWidth*mapHeight {
		return fmt.Errorf("expected a %d by %d board", mapWidth, mapHeight)
	}

	for i, tile := range board.Cells {
		x, y := i%mapWidth, i/mapWidth
		border := x == 0 || y == 0 || x == mapWidth-1 || y == mapHeight-1
		if border && tile != protocol.Terrain_TERRAIN_WALL {
			return fmt.Errorf("row %d, column %d: border must be a wall", y+1, x+1)
		}
	}

	if len(m.Spawns) != 4 {
		return fmt.Errorf("got %d spawn points, want 4 (P)", len(m.Spawns))
	}

	var starts []int
	for _, spawn := range m.Spawns {
		if spawn == nil || spawn.X <= 0 || spawn.X >= mapWidth-1 ||
			spawn.Y <= 0 || spawn.Y >= mapHeight-1 {
			return fmt.Errorf("spawn outside the board interior")
		}

		i := int(spawn.Y)*mapWidth + int(spawn.X)
		if board.Cells[i] != protocol.Terrain_TERRAIN_FLOOR || slices.Contains(starts, i) {
			return fmt.Errorf("row %d, column %d: blocked or duplicate spawn", spawn.Y+1, spawn.X+1)
		}
		starts = append(starts, i)
	}

	connected := reachableTiles(board, starts[0], true)
	for _, start := range starts {
		if !slices.Contains(connected, start) {
			return fmt.Errorf("row %d, column %d: walls isolate this spawn",
				start/mapWidth+1, start%mapWidth+1)
		}
		if !canEscapeOpeningBomb(board, start) {
			return fmt.Errorf("row %d, column %d: no escape from opening bomb",
				start/mapWidth+1, start%mapWidth+1)
		}
	}
	return nil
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
