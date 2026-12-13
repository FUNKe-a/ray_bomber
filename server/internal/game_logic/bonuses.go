package gamelogic

import (
	"math/rand/v2"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

// The map builder selects how a crate's contents are resolved at destruction.
type BonusStrategy interface {
	BonusAt(Position) protocol.Terrain
}

type RandomBonuses struct{}

func (RandomBonuses) BonusAt(Position) protocol.Terrain {
	// Keep the total drop chance at 40% regardless of the number of types.
	if rand.IntN(10) >= 4 {
		return protocol.Terrain_TERRAIN_UNSPECIFIED
	}
	pickups := [...]protocol.Terrain{
		protocol.Terrain_TERRAIN_BONUS_BOMB,
		protocol.Terrain_TERRAIN_BONUS_RANGE,
		protocol.Terrain_TERRAIN_BONUS_SPEED,
		protocol.Terrain_TERRAIN_BONUS_LIFE,
		protocol.Terrain_TERRAIN_PENALTY_BOMB,
		protocol.Terrain_TERRAIN_PENALTY_RANGE,
		protocol.Terrain_TERRAIN_PENALTY_SPEED,
	}
	return pickups[rand.IntN(len(pickups))]
}

type FixedBonuses map[Position]protocol.Terrain

func (bonuses FixedBonuses) BonusAt(position Position) protocol.Terrain {
	// A missing entry is TERRAIN_UNSPECIFIED (an empty crate).
	return bonuses[position]
}

func (m *Match) collectBonus(player *MatchPlayer) {
	bonus, found := m.bonuses[player.position]
	if !found || m.IsBlastActive(player.position) {
		return
	}

	switch bonus {
	case protocol.Terrain_TERRAIN_BONUS_BOMB:
		player.abilities = NewBombCapacityDecorator(player.abilities, 1)
	case protocol.Terrain_TERRAIN_PENALTY_BOMB:
		player.abilities = NewBombCapacityDecorator(player.abilities, -1)
	case protocol.Terrain_TERRAIN_BONUS_RANGE:
		player.abilities = NewBlastRangeDecorator(player.abilities, 1)
	case protocol.Terrain_TERRAIN_PENALTY_RANGE:
		player.abilities = NewBlastRangeDecorator(player.abilities, -1)
	case protocol.Terrain_TERRAIN_BONUS_SPEED:
		player.abilities = NewMovementIntervalDecorator(player.abilities, -1)
	case protocol.Terrain_TERRAIN_PENALTY_SPEED:
		player.abilities = NewMovementIntervalDecorator(player.abilities, 1)
	case protocol.Terrain_TERRAIN_BONUS_LIFE:
		if player.lives < m.rules.GetStartingLives() {
			player.lives++
		}
	}

	delete(m.bonuses, player.position)
	m.statsChanged = true
}
