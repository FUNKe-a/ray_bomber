package gamelogic

import (
	"math/rand/v2"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

const (
	mapWidth  = 19
	mapHeight = 13
)

type GameMap struct {
	Board   *protocol.Board
	Spawns  []*protocol.Cell
	Bonuses BonusStrategy
}

type MapBuilder interface {
	Reset()
	BuildSpawns()
	BuildWalls()
	BuildCrates()
	GetMap() *GameMap
}

type MapDirector struct {
	builder MapBuilder
}

func NewMapDirector(builder MapBuilder) *MapDirector {
	return &MapDirector{builder: builder}
}

func (d *MapDirector) Construct() (*GameMap, error) {
	d.builder.Reset()
	d.builder.BuildSpawns()
	d.builder.BuildWalls()
	d.builder.BuildCrates()

	gameMap := d.builder.GetMap()
	if err := validateGameMap(gameMap); err != nil {
		return nil, err
	}
	return gameMap, nil
}

func newFloorMap() *GameMap {
	cells := make([]protocol.Terrain, mapWidth*mapHeight)
	for i := range cells {
		cells[i] = protocol.Terrain_TERRAIN_FLOOR
	}

	return &GameMap{
		Bonuses: RandomBonuses{},
		Board: &protocol.Board{
			Width:  mapWidth,
			Height: mapHeight,
			Cells:  cells,
		},
	}
}

type defaultMapBuilder struct {
	result *GameMap
}

func (b *defaultMapBuilder) Reset() {
	b.result = newFloorMap()
}

func (b *defaultMapBuilder) BuildSpawns() {
	b.result.Spawns = []*protocol.Cell{
		{X: 1, Y: 1},
		{X: mapWidth - 2, Y: 1},
		{X: 1, Y: mapHeight - 2},
		{X: mapWidth - 2, Y: mapHeight - 2},
	}
}

func (b *defaultMapBuilder) BuildWalls() {
	board := b.result.Board

	for y := 0; y < mapHeight; y++ {
		for x := 0; x < mapWidth; x++ {
			border := x == 0 || y == 0 || x == mapWidth-1 || y == mapHeight-1
			pillar := x%2 == 0 && y%2 == 0

			if border || pillar {
				board.Cells[y*mapWidth+x] = protocol.Terrain_TERRAIN_WALL
			}
		}
	}
}

func (b *defaultMapBuilder) BuildCrates() {
	var protected [mapWidth * mapHeight]bool
	for _, spawn := range b.result.Spawns {
		start := int(spawn.Y)*mapWidth + int(spawn.X)

		// All four spawns are inside the border. Protecting a neighboring
		// wall is harmless because only floor tiles can become crates.
		for _, offset := range [...]int{0, -1, 1, -mapWidth, mapWidth} {
			protected[start+offset] = true
		}
	}

	board := b.result.Board
	var candidates []int
	for i, tile := range board.Cells {
		if tile == protocol.Terrain_TERRAIN_FLOOR && !protected[i] {
			candidates = append(candidates, i)
		}
	}

	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	crateCount := len(candidates) / 3
	for _, i := range candidates[:crateCount] {
		board.Cells[i] = protocol.Terrain_TERRAIN_CRATE
	}
}

func (b *defaultMapBuilder) GetMap() *GameMap {
	return b.result
}
