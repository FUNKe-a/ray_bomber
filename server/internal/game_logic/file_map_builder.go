package gamelogic

import (
	"bufio"
	"fmt"
	"os"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

type fileLayout [mapWidth * mapHeight]byte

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

			switch symbol {
			case '#', '.', 'C', 'S':
				layout[row*mapWidth+col] = byte(symbol)
			default:
				return nil, fmt.Errorf(
					"row %d, column %d: unknown tile %q", row+1, col+1, symbol,
				)
			}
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
		if symbol == 'S' {
			b.result.Spawns = append(b.result.Spawns, &protocol.Cell{
				X: int32(i % mapWidth),
				Y: int32(i / mapWidth),
			})
		}
	}
}

func (b *fileMapBuilder) BuildWalls() {
	b.placeTerrain('#', protocol.Terrain_TERRAIN_WALL)
}

func (b *fileMapBuilder) BuildCrates() {
	b.placeTerrain('C', protocol.Terrain_TERRAIN_CRATE)
}

func (b *fileMapBuilder) placeTerrain(symbol byte, terrain protocol.Terrain) {
	for i, tile := range b.layout {
		if tile == symbol {
			b.result.Board.Cells[i] = terrain
		}
	}
}

func (b *fileMapBuilder) GetMap() *GameMap {
	return b.result
}
