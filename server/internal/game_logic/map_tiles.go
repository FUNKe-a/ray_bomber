package gamelogic

import "github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"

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

// Visitor: an operation on map file tiles. Each tile calls the method
// for its own type, so an operation never has to check tile types.
type MapTileVisitor interface {
	VisitWall(tile *WallTile, position Position)
	VisitFloor(tile *FloorTile, position Position)
	VisitSpawn(tile *SpawnTile, position Position)
	VisitCrate(tile *CrateTile, position Position)
}

// Flyweight: a tile does not store its position. Every cell of the same
// kind shares one tile object, and the layout passes the position in.
type MapTile interface {
	Accept(visitor MapTileVisitor, position Position)
}

type WallTile struct{}
type FloorTile struct{}
type SpawnTile struct{}

type CrateTile struct {
	bonus protocol.Terrain // TERRAIN_UNSPECIFIED for an empty crate.
}

func (t *WallTile) Accept(visitor MapTileVisitor, position Position) {
	visitor.VisitWall(t, position)
}

func (t *FloorTile) Accept(visitor MapTileVisitor, position Position) {
	visitor.VisitFloor(t, position)
}

func (t *SpawnTile) Accept(visitor MapTileVisitor, position Position) {
	visitor.VisitSpawn(t, position)
}

func (t *CrateTile) Accept(visitor MapTileVisitor, position Position) {
	visitor.VisitCrate(t, position)
}

// Returns nil for an unknown symbol.
func newMapTile(symbol rune) MapTile {
	switch symbol {
	case '#':
		return &WallTile{}
	case '.':
		return &FloorTile{}
	case 'P':
		return &SpawnTile{}
	}

	if bonus, crate := crateContents[symbol]; crate {
		return &CrateTile{bonus: bonus}
	}
	return nil
}

// Flyweight factory: creates each kind of tile once and then reuses it.
// Tiles are never modified, so sharing them is safe.
type MapTileFactory struct {
	tiles map[rune]MapTile
}

func NewMapTileFactory() *MapTileFactory {
	return &MapTileFactory{tiles: make(map[rune]MapTile)}
}

// Returns nil for an unknown symbol.
func (f *MapTileFactory) GetTile(symbol rune) MapTile {
	if tile, exists := f.tiles[symbol]; exists {
		return tile
	}

	tile := newMapTile(symbol)
	if tile != nil {
		f.tiles[symbol] = tile
	}
	return tile
}

func (f *MapTileFactory) TileCount() int {
	return len(f.tiles)
}

// Ignores every tile. Each visitor overrides the tiles it handles.
type baseTileVisitor struct{}

func (baseTileVisitor) VisitWall(*WallTile, Position)   {}
func (baseTileVisitor) VisitFloor(*FloorTile, Position) {}
func (baseTileVisitor) VisitSpawn(*SpawnTile, Position) {}
func (baseTileVisitor) VisitCrate(*CrateTile, Position) {}

// A new operation added without changing the tile types:
// counts the crates of a map file and what they contain.
type crateSummaryVisitor struct {
	baseTileVisitor
	empty     int
	bonuses   int
	penalties int
}

func (v *crateSummaryVisitor) VisitCrate(tile *CrateTile, _ Position) {
	switch tile.bonus {
	case protocol.Terrain_TERRAIN_UNSPECIFIED:
		v.empty++
	case protocol.Terrain_TERRAIN_PENALTY_BOMB,
		protocol.Terrain_TERRAIN_PENALTY_RANGE,
		protocol.Terrain_TERRAIN_PENALTY_SPEED:
		v.penalties++
	default:
		v.bonuses++
	}
}
