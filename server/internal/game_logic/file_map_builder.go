package gamelogic

import (
	"bufio"
	"fmt"
	"os"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

type fileLayout [mapWidth * mapHeight]rune

var crateContents = map[rune]protocol.Terrain{
	'C': protocol.Terrain_TERRAIN_UNSPECIFIED,
	'B': protocol.Terrain_TERRAIN_BONUS_BOMB,
	'b': protocol.Terrain_TERRAIN_PENALTY_BOMB,
	'R': protocol.Terrain_TERRAIN_BONUS_RANGE,
	'r': protocol.Terrain_TERRAIN_PENALTY_RANGE,
	'S': protocol.Terrain_TERRAIN_BONUS_SPEED,
	's': protocol.Terrain_TERRAIN_PENALTY_SPEED,
	'+': protocol.Terrain_TERRAIN_BONUS_LIFE,
}

func readFileLayout(path string) (*fileLayout, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	layout := new(fileLayout)
	scanner := bufio.NewScanner(file)
	row := 0

	for scanner.Scan() {
		if row >= mapHeight {
			return nil, fmt.Errorf("row %d: expected only %d rows", row+1, mapHeight)
		}

		col := 0
		for _, symbol := range scanner.Text() {
			if symbol == ' ' || symbol == '\t' {
				continue
			}
			if col >= mapWidth {
				return nil, fmt.Errorf("row %d: more than %d tiles", row+1, mapWidth)
			}

			_, crate := crateContents[symbol]
			if !crate && symbol != '#' && symbol != '.' && symbol != 'P' {
				return nil, fmt.Errorf(
					"row %d, column %d: unknown tile %q", row+1, col+1, symbol,
				)
			}
			layout[row*mapWidth+col] = symbol
			col++
		}

		if col != mapWidth {
			return nil, fmt.Errorf("row %d: got %d tiles, want %d", row+1, col, mapWidth)
		}
		row++
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if row != mapHeight {
		return nil, fmt.Errorf("got %d rows, want %d", row, mapHeight)
	}
	return layout, nil
}

type fileMapBuilder struct {
	layout *fileLayout
	result *GameMap
}

func (b *fileMapBuilder) Reset() {
	b.result = newFloorMap()
}

func (b *fileMapBuilder) BuildSpawns() {
	for i, symbol := range b.layout {
		if symbol == 'P' {
			b.result.Spawns = append(b.result.Spawns, &protocol.Cell{
				X: int32(i % mapWidth),
				Y: int32(i / mapWidth),
			})
		}
	}
}

func (b *fileMapBuilder) BuildWalls() {
	for i, symbol := range b.layout {
		if symbol == '#' {
			b.result.Board.Cells[i] = protocol.Terrain_TERRAIN_WALL
		}
	}
}

func (b *fileMapBuilder) BuildCrates() {
	bonuses := make(FixedBonuses)
	for i, symbol := range b.layout {
		bonus, crate := crateContents[symbol]
		if !crate {
			continue
		}

		// All crates look identical to clients until destroyed.
		b.result.Board.Cells[i] = protocol.Terrain_TERRAIN_CRATE
		if bonus != protocol.Terrain_TERRAIN_UNSPECIFIED {
			position := Position{X: int32(i % mapWidth), Y: int32(i / mapWidth)}
			bonuses[position] = bonus
		}
	}
	b.result.Bonuses = bonuses
}

func (b *fileMapBuilder) GetMap() *GameMap {
	return b.result
}
