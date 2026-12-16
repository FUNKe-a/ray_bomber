package gamelogic

import (
	"net"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

const allowed = protocol.RejectionReason_REJECTION_UNSPECIFIED

// Available chains:
var (
	requestChain = newRequestChain()
	moveChain    = newMoveChain()
	bombChain    = newBombChain()
)

// Chain of Responsibility: each check rejects the action or passes it on.
type ActionCheck interface {
	SetNext(next ActionCheck) ActionCheck
	Check(ctx *ActionContext) protocol.RejectionReason
}

type ActionContext struct {
	match     *Match
	player    *MatchPlayer // Nil if not in the match.
	roundID   uint64
	requestID uint64
	step      *Position
}

func (m *Match) newContext(conn net.Conn) *ActionContext {
	return &ActionContext{match: m, player: m.Players[conn]}
}

// A move's target, or the player's own cell.
func (ctx *ActionContext) cell() Position {
	position := ctx.player.position
	if ctx.step != nil {
		position.X += ctx.step.X
		position.Y += ctx.step.Y
	}
	return position
}

type baseCheck struct {
	next ActionCheck
}

func (b *baseCheck) SetNext(next ActionCheck) ActionCheck {
	b.next = next
	return next
}

func (b *baseCheck) passOn(ctx *ActionContext) protocol.RejectionReason {
	if b.next == nil {
		return allowed
	}
	return b.next.Check(ctx)
}

func newRequestChain() ActionCheck {
	first := &StartedCheck{}
	first.SetNext(&RoundCheck{}).
		SetNext(&InMatchCheck{}).
		SetNext(&RequestIDCheck{}).
		SetNext(&AliveCheck{})
	return first
}

func newMoveChain() ActionCheck {
	first := &InMatchCheck{}
	first.SetNext(&AliveCheck{}).
		SetNext(&CooldownCheck{}).
		SetNext(&InBoundsCheck{}).
		SetNext(&FloorCheck{}).
		SetNext(&NoBombCheck{}).
		SetNext(&NoOtherPlayerCheck{})
	return first
}

func newBombChain() ActionCheck {
	first := &InMatchCheck{}
	first.SetNext(&AliveCheck{}).
		SetNext(&BombCapacityCheck{}).
		SetNext(&NoBombCheck{}).
		SetNext(&FloorCheck{}).
		SetNext(&BombIDCheck{})
	return first
}

type StartedCheck struct{ baseCheck }

func (c *StartedCheck) Check(ctx *ActionContext) protocol.RejectionReason {
	if !ctx.match.started {
		return protocol.RejectionReason_REJECTION_WRONG_PHASE
	}
	return c.passOn(ctx)
}

type RoundCheck struct{ baseCheck }

func (c *RoundCheck) Check(ctx *ActionContext) protocol.RejectionReason {
	if ctx.roundID != ctx.match.id {
		return protocol.RejectionReason_REJECTION_STALE_ROUND
	}
	return c.passOn(ctx)
}

// Must come before checks that read ctx.player.
type InMatchCheck struct{ baseCheck }

func (c *InMatchCheck) Check(ctx *ActionContext) protocol.RejectionReason {
	if ctx.player == nil {
		return protocol.RejectionReason_REJECTION_INVALID_REQUEST
	}
	return c.passOn(ctx)
}

// A request rejected by a later check still uses up its ID.
type RequestIDCheck struct{ baseCheck }

func (c *RequestIDCheck) Check(ctx *ActionContext) protocol.RejectionReason {
	if ctx.requestID == 0 || ctx.requestID <= ctx.player.lastRequestID {
		return protocol.RejectionReason_REJECTION_INVALID_REQUEST
	}
	ctx.player.lastRequestID = ctx.requestID
	return c.passOn(ctx)
}

type AliveCheck struct{ baseCheck }

func (c *AliveCheck) Check(ctx *ActionContext) protocol.RejectionReason {
	if ctx.player.Eliminated || ctx.player.lives == 0 {
		return protocol.RejectionReason_REJECTION_PLAYER_ELIMINATED
	}
	return c.passOn(ctx)
}

type CooldownCheck struct{ baseCheck }

func (c *CooldownCheck) Check(ctx *ActionContext) protocol.RejectionReason {
	if ctx.match.serverTick < ctx.player.nextMoveTick {
		return protocol.RejectionReason_REJECTION_MOVE_COOLDOWN
	}
	return c.passOn(ctx)
}

// Must come before checks that read the board at ctx.cell().
type InBoundsCheck struct{ baseCheck }

func (c *InBoundsCheck) Check(ctx *ActionContext) protocol.RejectionReason {
	cell := ctx.cell()
	width := int32(ctx.match.board.GetWidth())
	height := int32(ctx.match.board.GetHeight())

	if cell.X < 0 || cell.X >= width || cell.Y < 0 || cell.Y >= height {
		return protocol.RejectionReason_REJECTION_TILE_BLOCKED
	}
	return c.passOn(ctx)
}

type FloorCheck struct{ baseCheck }

func (c *FloorCheck) Check(ctx *ActionContext) protocol.RejectionReason {
	cell := ctx.cell()
	index := int(cell.Y)*int(ctx.match.board.GetWidth()) + int(cell.X)

	if ctx.match.board.Cells[index] != protocol.Terrain_TERRAIN_FLOOR {
		return protocol.RejectionReason_REJECTION_TILE_BLOCKED
	}
	return c.passOn(ctx)
}

type NoBombCheck struct{ baseCheck }

func (c *NoBombCheck) Check(ctx *ActionContext) protocol.RejectionReason {
	if _, occupied := ctx.match.bombAt[ctx.cell()]; occupied {
		return protocol.RejectionReason_REJECTION_TILE_BLOCKED
	}
	return c.passOn(ctx)
}

type NoOtherPlayerCheck struct{ baseCheck }

func (c *NoOtherPlayerCheck) Check(ctx *ActionContext) protocol.RejectionReason {
	cell := ctx.cell()
	for _, other := range ctx.match.Players {
		if !other.Eliminated && other.position == cell {
			return protocol.RejectionReason_REJECTION_TILE_BLOCKED
		}
	}
	return c.passOn(ctx)
}

type BombCapacityCheck struct{ baseCheck }

func (c *BombCapacityCheck) Check(ctx *ActionContext) protocol.RejectionReason {
	if ctx.player.activeBombs >= ctx.player.abilities.GetBombCapacity() {
		return protocol.RejectionReason_REJECTION_BOMB_CAPACITY_REACHED
	}
	return c.passOn(ctx)
}

type BombIDCheck struct{ baseCheck }

func (c *BombIDCheck) Check(ctx *ActionContext) protocol.RejectionReason {
	if ctx.match.nextBombID == 0 {
		return protocol.RejectionReason_REJECTION_INVALID_REQUEST
	}
	return c.passOn(ctx)
}
