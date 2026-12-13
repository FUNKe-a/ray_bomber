package gamelogic

type PlayerAbilities interface {
	GetBombCapacity() uint32
	GetBlastRange() uint32
	GetMovementIntervalTicks() uint32
}

type BasePlayerAbilities struct {
	bombCapacity          uint32
	blastRange            uint32
	movementIntervalTicks uint32
}

func NewBasePlayerAbilities(
	bombCapacity uint32,
	blastRange uint32,
	movementIntervalTicks uint32,
) *BasePlayerAbilities {
	return &BasePlayerAbilities{
		bombCapacity:          bombCapacity,
		blastRange:            blastRange,
		movementIntervalTicks: movementIntervalTicks,
	}
}

func (a *BasePlayerAbilities) GetBombCapacity() uint32 {
	return a.bombCapacity
}

func (a *BasePlayerAbilities) GetBlastRange() uint32 {
	return a.blastRange
}

func (a *BasePlayerAbilities) GetMovementIntervalTicks() uint32 {
	return a.movementIntervalTicks
}

type PlayerAbilitiesDecorator struct {
	abilities PlayerAbilities
}

func (d *PlayerAbilitiesDecorator) GetBombCapacity() uint32 {
	return d.abilities.GetBombCapacity()
}

func (d *PlayerAbilitiesDecorator) GetBlastRange() uint32 {
	return d.abilities.GetBlastRange()
}

func (d *PlayerAbilitiesDecorator) GetMovementIntervalTicks() uint32 {
	return d.abilities.GetMovementIntervalTicks()
}

// Clamp each pickup before applying the next one. A penalty at the minimum
// must not cancel a later upgrade.
func adjustedAbility(value uint32, delta int32) uint32 {
	return uint32(max(1, int64(value)+int64(delta)))
}

type BombCapacityDecorator struct {
	PlayerAbilitiesDecorator
	delta int32
}

func NewBombCapacityDecorator(
	abilities PlayerAbilities,
	delta int32,
) *BombCapacityDecorator {
	return &BombCapacityDecorator{
		PlayerAbilitiesDecorator: PlayerAbilitiesDecorator{
			abilities: abilities,
		},
		delta: delta,
	}
}

func (d *BombCapacityDecorator) GetBombCapacity() uint32 {
	return adjustedAbility(d.abilities.GetBombCapacity(), d.delta)
}

type BlastRangeDecorator struct {
	PlayerAbilitiesDecorator
	delta int32
}

func NewBlastRangeDecorator(
	abilities PlayerAbilities,
	delta int32,
) *BlastRangeDecorator {
	return &BlastRangeDecorator{
		PlayerAbilitiesDecorator: PlayerAbilitiesDecorator{
			abilities: abilities,
		},
		delta: delta,
	}
}

func (d *BlastRangeDecorator) GetBlastRange() uint32 {
	return adjustedAbility(d.abilities.GetBlastRange(), d.delta)
}

type MovementIntervalDecorator struct {
	PlayerAbilitiesDecorator
	delta int32
}

func NewMovementIntervalDecorator(
	abilities PlayerAbilities,
	delta int32,
) *MovementIntervalDecorator {
	return &MovementIntervalDecorator{
		PlayerAbilitiesDecorator: PlayerAbilitiesDecorator{
			abilities: abilities,
		},
		delta: delta,
	}
}

func (d *MovementIntervalDecorator) GetMovementIntervalTicks() uint32 {
	return adjustedAbility(d.abilities.GetMovementIntervalTicks(), d.delta)
}
