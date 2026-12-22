package gamelogic

import (
	"bufio"
	"fmt"
	"os"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

type fileLayout [mapWidth * mapHeight]MapTile

// Visitor: the object structure. Passes every tile to the visitor in row order.
func (layout *fileLayout) accept(visitor MapTileVisitor) {
	for i, tile := range layout {
		position := Position{X: int32(i % mapWidth), Y: int32(i / mapWidth)}
		tile.Accept(visitor, position)
	}
}

func readFileLayout(path string, tiles *MapTileFactory) (*fileLayout, error) {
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

			tile := tiles.GetTile(symbol)
			if tile == nil {
				return nil, fmt.Errorf(
					"row %d, column %d: unknown tile %q", row+1, col+1, symbol,
				)
			}
			layout[row*mapWidth+col] = tile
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

// Each build step is a visitor that handles only one type of tile.
func (b *fileMapBuilder) BuildSpawns() {
	b.layout.accept(&spawnVisitor{result: b.result})
}

func (b *fileMapBuilder) BuildWalls() {
	b.layout.accept(&wallVisitor{board: b.result.Board})
}

func (b *fileMapBuilder) BuildCrates() {
	visitor := &crateVisitor{board: b.result.Board, bonuses: make(FixedBonuses)}
	b.layout.accept(visitor)
	b.result.Bonuses = visitor.bonuses
}

func (b *fileMapBuilder) GetMap() *GameMap {
	return b.result
}

type spawnVisitor struct {
	baseTileVisitor
	result *GameMap
}

func (v *spawnVisitor) VisitSpawn(_ *SpawnTile, position Position) {
	v.result.Spawns = append(v.result.Spawns, &protocol.Cell{
		X: position.X,
		Y: position.Y,
	})
}

type wallVisitor struct {
	baseTileVisitor
	board *protocol.Board
}

func (v *wallVisitor) VisitWall(_ *WallTile, position Position) {
	index := int(position.Y)*mapWidth + int(position.X)
	v.board.Cells[index] = protocol.Terrain_TERRAIN_WALL
}

type crateVisitor struct {
	baseTileVisitor
	board   *protocol.Board
	bonuses FixedBonuses
}

func (v *crateVisitor) VisitCrate(tile *CrateTile, position Position) {
	// All crates look identical to clients until destroyed.
	index := int(position.Y)*mapWidth + int(position.X)
	v.board.Cells[index] = protocol.Terrain_TERRAIN_CRATE

	if tile.bonus != protocol.Terrain_TERRAIN_UNSPECIFIED {
		v.bonuses[position] = tile.bonus
	}
}
