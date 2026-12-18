package gamelogic

import "github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"

type Position struct {
	X int32
	Y int32
}

// Iterator: the aggregate that creates ray iterators.
type ExplosionBoard interface {
	TerrainAt(Position) protocol.Terrain
	HasBomb(Position) bool
	Ray(origin Position, direction Position, blastRange uint32) CellIterator
}

type ExplosionStrategy interface {
	Calculate(
		board ExplosionBoard,
		origin Position,
		blastRange uint32,
	) []Position
}

type CrossBlastStrategy struct{}
type DiagonalBlastStrategy struct{}
type HorizontalBlastStrategy struct{}
type VerticalBlastStrategy struct{}

// Compile-time checks that all four types implement the interface.
var (
	_ ExplosionStrategy = CrossBlastStrategy{}
	_ ExplosionStrategy = DiagonalBlastStrategy{}
	_ ExplosionStrategy = HorizontalBlastStrategy{}
	_ ExplosionStrategy = VerticalBlastStrategy{}
)

func (CrossBlastStrategy) Calculate(
	board ExplosionBoard,
	origin Position,
	blastRange uint32,
) []Position {
	return calculateRays(board, origin, blastRange, []Position{
		{X: 0, Y: -1},
		{X: 1, Y: 0},
		{X: 0, Y: 1},
		{X: -1, Y: 0},
	})
}

func (DiagonalBlastStrategy) Calculate(
	board ExplosionBoard,
	origin Position,
	blastRange uint32,
) []Position {
	return calculateRays(board, origin, blastRange, []Position{
		{X: -1, Y: -1},
		{X: 1, Y: -1},
		{X: 1, Y: 1},
		{X: -1, Y: 1},
	})
}

func (HorizontalBlastStrategy) Calculate(
	board ExplosionBoard,
	origin Position,
	blastRange uint32,
) []Position {
	return calculateRays(board, origin, blastRange, []Position{
		{X: -1, Y: 0},
		{X: 1, Y: 0},
	})
}

func (VerticalBlastStrategy) Calculate(
	board ExplosionBoard,
	origin Position,
	blastRange uint32,
) []Position {
	return calculateRays(board, origin, blastRange, []Position{
		{X: 0, Y: -1},
		{X: 0, Y: 1},
	})
}

// Each direction is a unit step along one explosion ray.
// The origin is assumed to be a valid bomb position.
func calculateRays(
	board ExplosionBoard,
	origin Position,
	blastRange uint32,
	directions []Position,
) []Position {
	cells := []Position{origin}

	for _, direction := range directions {
		ray := board.Ray(origin, direction, blastRange)
		for ray.HasNext() {
			cells = append(cells, ray.Next())
		}
	}

	return cells
}

type CellIterator interface {
	HasNext() bool
	Next() Position
}

// Yields the cells one explosion ray reaches, nearest first.
type RayIterator struct {
	board     ExplosionBoard
	current   Position
	direction Position
	remaining uint32
	stopped   bool
}

func (it *RayIterator) HasNext() bool {
	_, ok := it.peek()
	return ok
}

func (it *RayIterator) Next() Position {
	next, _ := it.peek()
	it.current = next
	it.remaining--

	// Crates and bombs are included, but stop the ray.
	if it.board.TerrainAt(next) == protocol.Terrain_TERRAIN_CRATE ||
		it.board.HasBomb(next) {
		it.stopped = true
	}

	return next
}

func (it *RayIterator) peek() (Position, bool) {
	if it.stopped || it.remaining == 0 {
		return Position{}, false
	}

	d := it.direction
	wall := func(position Position) bool {
		return it.board.TerrainAt(position) == protocol.Terrain_TERRAIN_WALL
	}

	// A diagonal ray cannot pass around a wall corner.
	if d.X != 0 && d.Y != 0 &&
		(wall(Position{X: it.current.X + d.X, Y: it.current.Y}) ||
			wall(Position{X: it.current.X, Y: it.current.Y + d.Y})) {
		return Position{}, false
	}

	// Walls and board boundaries are excluded.
	next := Position{X: it.current.X + d.X, Y: it.current.Y + d.Y}
	if wall(next) {
		return Position{}, false
	}

	return next, true
}

// Read-only view used for all explosions within one simulation tick.
type explosionView struct {
	board *protocol.Board
	bombs map[Position]uint64
}

func (view explosionView) TerrainAt(
	position Position,
) protocol.Terrain {
	width := int32(view.board.GetWidth())
	height := int32(view.board.GetHeight())

	if position.X < 0 || position.X >= width ||
		position.Y < 0 || position.Y >= height {
		return protocol.Terrain_TERRAIN_WALL
	}

	index := int(position.Y)*int(width) + int(position.X)

	return view.board.Cells[index]
}

func (view explosionView) Ray(
	origin Position,
	direction Position,
	blastRange uint32,
) CellIterator {
	return &RayIterator{
		board:     view,
		current:   origin,
		direction: direction,
		remaining: blastRange,
	}
}

func (view explosionView) HasBomb(position Position) bool {
	_, exists := view.bombs[position]
	return exists
}
