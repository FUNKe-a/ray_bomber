package gamelogic

import (
	"net"
	"slices"
	"testing"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

func testRound(t *testing.T) (*Match, net.Conn, net.Conn) {
	t.Helper()
	first, second := net.Pipe()
	t.Cleanup(func() {
		first.Close()
		second.Close()
	})
	board := newFloorMap()
	board.Spawns = []*protocol.Cell{{X: 1, Y: 1}, {X: 10, Y: 1}}
	m := NewMatch(slices.Values([]net.Conn{first, second}), board)
	m.Players[first].ID, m.Players[second].ID = 1, 2
	m.Players[first].position = Position{X: 1, Y: 1}
	m.Players[second].position = Position{X: 10, Y: 1}
	m.Start()
	return m, first, second
}

func advance(m *Match, ticks uint32) RoundStepResult {
	var step RoundStepResult
	for range ticks {
		m.BeginTick()
		m.ResolveBombs()
		step = m.ResolveRoundStep()
	}
	return step
}

func TestThreeSeparateBlastsEliminatePlayer(t *testing.T) {
	m, first, second := testRound(t)
	player := m.Players[first]
	if player.lives != 3 || m.Players[second].lives != 3 || m.GetRules().StartingLives != 3 {
		t.Fatal("players must start with three lives")
	}
	for remaining := 2; remaining >= 0; remaining-- {
		if _, reason := m.PlaceBomb(first, player.ID); reason != 0 {
			t.Fatal(reason)
		}
		step := advance(m, m.rules.BombFuseTicks)
		snapshot := m.TakeWorldSnapshot()
		if got := snapshot.GetPlayerStats()[player.ID].GetLives(); got != uint32(remaining) {
			t.Fatalf("got %d lives, want %d", got, remaining)
		}
		if remaining == 0 {
			if len(step.Eliminations) != 1 || step.Eliminations[0].PlayerId != player.ID ||
				step.Result.GetWinnerId() != m.Players[second].ID || !player.Eliminated {
				t.Fatal("last hit should eliminate player and declare the winner")
			}
			break
		}
		if len(step.Eliminations) != 0 || step.Result != nil {
			t.Fatal("round ended before the last hit")
		}
		advance(m, m.rules.BlastDurationTicks)
		if player.lives != uint32(remaining) {
			t.Fatal("lingering blast dealt repeated damage")
		}
	}
}

func TestEnteringActiveBlastPublishesStatsOnce(t *testing.T) {
	m, first, _ := testRound(t)
	m.blasts[Position{X: 2, Y: 1}] = 10
	m.blasts[Position{X: 3, Y: 1}] = 10
	m.TakeWorldSnapshot()
	m.BeginTick()
	right := &protocol.Cell{X: 1}
	if _, reason := m.MovePlayer(first, right); reason != 0 {
		t.Fatal(reason)
	}
	m.ResolveRoundStep()
	if got := m.TakeWorldSnapshot().GetPlayerStats()[1].GetLives(); got != 2 {
		t.Fatalf("unchanged board must still publish two remaining lives, got %d", got)
	}
	advance(m, m.rules.MovementIntervalTicks)
	if _, reason := m.MovePlayer(first, right); reason != 0 {
		t.Fatal(reason)
	}
	if m.TakeWorldSnapshot() != nil || m.Players[first].lives != 2 {
		t.Fatal("moving within one blast must not cause another hit")
	}
}

func TestDistinctActiveBlastsCanBeHitInEitherOrder(t *testing.T) {
	m, first, _ := testRound(t)
	m.blasts[Position{X: 2, Y: 1}] = 10
	m.blasts[Position{X: 3, Y: 1}] = 9
	for _, dx := range []int32{1, 1, -1} {
		if _, reason := m.MovePlayer(first, &protocol.Cell{X: dx}); reason != 0 {
			t.Fatal(reason)
		}
		advance(m, m.rules.MovementIntervalTicks)
	}
	if m.Players[first].lives != 1 {
		t.Fatal("two distinct blasts and one re-entry should cost two lives")
	}
}

func TestCrateRevealsBonusAfterBlast(t *testing.T) {
	m, first, _ := testRound(t)
	const index = mapWidth + 2
	m.board.Cells[index] = protocol.Terrain_TERRAIN_CRATE
	m.bonusStrategy = FixedBonuses{{X: 2, Y: 1}: protocol.Terrain_TERRAIN_BONUS_LIFE}
	if _, reason := m.PlaceBomb(first, 1); reason != 0 {
		t.Fatal(reason)
	}
	advance(m, m.rules.BombFuseTicks)
	if m.GetBoard().Cells[index] != protocol.Terrain_TERRAIN_EXPLOSION {
		t.Fatal("blast should cover the bonus")
	}
	advance(m, m.rules.BlastDurationTicks)
	if m.TakeWorldSnapshot().Board.Cells[index] != protocol.Terrain_TERRAIN_BONUS_LIFE {
		t.Fatal("bonus was not revealed")
	}
	if _, reason := m.MovePlayer(first, &protocol.Cell{X: 1}); reason != 0 {
		t.Fatal(reason)
	}
	advance(m, 1)
	snapshot := m.TakeWorldSnapshot()
	if snapshot.Board.Cells[index] != protocol.Terrain_TERRAIN_FLOOR ||
		snapshot.PlayerStats[1].Lives != 3 {
		t.Fatal("expected a single life pickup and an empty cell")
	}
}

func TestLifeAtFullHealthIsConsumed(t *testing.T) {
	m, first, _ := testRound(t)
	m.bonuses[Position{X: 2, Y: 1}] = protocol.Terrain_TERRAIN_BONUS_LIFE
	m.TakeWorldSnapshot()
	if _, reason := m.MovePlayer(first, &protocol.Cell{X: 1}); reason != 0 {
		t.Fatal(reason)
	}
	snapshot := m.TakeWorldSnapshot()
	if snapshot.PlayerStats[1].Lives != 3 || snapshot.Board.Cells[mapWidth+2] != protocol.Terrain_TERRAIN_FLOOR {
		t.Fatal("a life pickup at full health must disappear without granting a fourth life")
	}
}

func TestPenaltiesAndUpgradesInPickupOrder(t *testing.T) {
	m, first, _ := testRound(t)
	for _, step := range []struct {
		symbol                      rune
		bombs, blastRange, interval uint32
	}{
		{'b', 1, 2, 3},
		{'B', 2, 2, 3},
		{'b', 1, 2, 3},
		{'r', 1, 1, 3},
		{'r', 1, 1, 3},
		{'R', 1, 2, 3},
		{'s', 1, 2, 4},
		{'S', 1, 2, 3},
	} {
		to := m.Players[first].position
		to.X++
		m.bonuses[to] = crateContents[step.symbol]
		if _, reason := m.MovePlayer(first, &protocol.Cell{X: 1}); reason != 0 {
			t.Fatalf("%c: %v", step.symbol, reason)
		}
		stats := m.TakeWorldSnapshot().PlayerStats[1]
		if stats.BombCapacity != step.bombs || stats.BlastRange != step.blastRange ||
			stats.MovementIntervalTicks != step.interval || len(m.bonuses) != 0 {
			t.Fatalf("unexpected stats after %c: %v", step.symbol, stats)
		}
		advance(m, step.interval-1)
		if _, reason := m.MovePlayer(first, &protocol.Cell{X: 1}); reason != protocol.RejectionReason_REJECTION_MOVE_COOLDOWN {
			t.Fatalf("%c: movement allowed too early", step.symbol)
		}
		advance(m, 1)
	}
}

func TestPenaltiesLeaveActiveBombsIntact(t *testing.T) {
	m, first, _ := testRound(t)
	player := m.Players[first]
	for _, symbol := range []rune{'B', 'R'} {
		m.bonuses[player.position] = crateContents[symbol]
		m.collectBonus(player)
	}
	for range 2 {
		if _, reason := m.PlaceBomb(first, player.ID); reason != 0 {
			t.Fatal(reason)
		}
		if _, reason := m.MovePlayer(first, &protocol.Cell{X: 1}); reason != 0 {
			t.Fatal(reason)
		}
		advance(m, m.rules.MovementIntervalTicks)
	}
	for _, symbol := range []rune{'b', 'r'} {
		m.bonuses[player.position] = crateContents[symbol]
		m.collectBonus(player)
	}
	if len(m.bombs) != 2 || player.abilities.GetBlastRange() != 2 || player.abilities.GetBombCapacity() != 1 {
		t.Fatal("penalties should only affect future placements")
	}
	for _, bomb := range m.bombs {
		if bomb.BlastRange != 3 {
			t.Fatal("range penalty changed an active bomb")
		}
	}
	if _, reason := m.PlaceBomb(first, player.ID); reason != protocol.RejectionReason_REJECTION_BOMB_CAPACITY_REACHED {
		t.Fatalf("expected reduced capacity to block placement, got %v", reason)
	}
}

func TestBonusesStackAndOnlyAffectCollector(t *testing.T) {
	m, first, _ := testRound(t)
	for _, bonus := range []protocol.Terrain{
		protocol.Terrain_TERRAIN_BONUS_BOMB,
		protocol.Terrain_TERRAIN_BONUS_RANGE,
		protocol.Terrain_TERRAIN_BONUS_LIFE,
		protocol.Terrain_TERRAIN_BONUS_SPEED,
		protocol.Terrain_TERRAIN_BONUS_SPEED,
		protocol.Terrain_TERRAIN_BONUS_SPEED,
	} {
		to := m.Players[first].position
		to.X++
		m.bonuses[to] = bonus
		if _, reason := m.MovePlayer(first, &protocol.Cell{X: 1}); reason != 0 {
			t.Fatal(reason)
		}
		advance(m, m.rules.MovementIntervalTicks)
	}
	stats := m.TakeWorldSnapshot().PlayerStats
	if stats[1].Lives != 3 || stats[1].BombCapacity != 2 || stats[1].BlastRange != 3 ||
		stats[1].MovementIntervalTicks != 1 || len(m.bonuses) != 0 {
		t.Fatalf("unexpected collector stats: %v", stats[1])
	}
	if stats[2].Lives != 3 || stats[2].BombCapacity != 1 || stats[2].BlastRange != 2 ||
		stats[2].MovementIntervalTicks != 3 {
		t.Fatalf("other player affected: %v", stats[2])
	}
	for range 2 {
		id, reason := m.PlaceBomb(first, 1)
		if reason != 0 || m.bombs[id].BlastRange != 3 {
			t.Fatalf("expected upgraded bomb, got %v", reason)
		}
		if _, reason := m.MovePlayer(first, &protocol.Cell{X: -1}); reason != 0 {
			t.Fatal(reason)
		}
		advance(m, 1)
	}
	if _, reason := m.PlaceBomb(first, 1); reason != protocol.RejectionReason_REJECTION_BOMB_CAPACITY_REACHED {
		t.Fatalf("unexpected third bomb result: %v", reason)
	}
}
