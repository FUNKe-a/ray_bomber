package gamelogic

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FUNKe-a/ray_bomber/server/internal/gen/protocol"
)

func TestMapBonusStrategies(t *testing.T) {
	room := &Lobby{}
	m, err := room.StartMatch()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := m.bonusStrategy.(RandomBonuses); !ok {
		t.Fatal("generated maps should roll a bonus on crate destruction")
	}

	if err := room.LoadMapDirectory("../../maps"); err != nil {
		t.Fatal(err)
	}
	for range room.rotation.layouts {
		m, err := room.StartMatch()
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := m.bonusStrategy.(FixedBonuses); !ok {
			t.Fatal("file maps must use only the bonuses in the file")
		}
		room.AdvanceMapRotation()
	}
}

func TestFileCrateContents(t *testing.T) {
	const layout = `###################
#P...............P#
#.................#
#....CBRS+brs.....#
#.................#
#.................#
#.................#
#.................#
#.................#
#.................#
#.................#
#P...............P#
###################`
	dir := t.TempDir()
	path := filepath.Join(dir, "1.txt")
	if err := os.WriteFile(path, []byte(layout), 0600); err != nil {
		t.Fatal(err)
	}
	room := &Lobby{}
	if err := room.LoadMapDirectory(dir); err != nil {
		t.Fatal(err)
	}
	first, second := net.Pipe()
	defer first.Close()
	defer second.Close()
	room.AddMember(first, "First")
	room.AddMember(second, "Second")

	for offset, want := range []protocol.Terrain{
		protocol.Terrain_TERRAIN_FLOOR,
		protocol.Terrain_TERRAIN_BONUS_BOMB,
		protocol.Terrain_TERRAIN_BONUS_RANGE,
		protocol.Terrain_TERRAIN_BONUS_SPEED,
		protocol.Terrain_TERRAIN_BONUS_LIFE,
		protocol.Terrain_TERRAIN_PENALTY_BOMB,
		protocol.Terrain_TERRAIN_PENALTY_RANGE,
		protocol.Terrain_TERRAIN_PENALTY_SPEED,
	} {
		m, err := room.StartMatch()
		if err != nil {
			t.Fatal(err)
		}
		x := 5 + offset
		index := 3*mapWidth + x
		if got := m.GetBoard().Cells[index]; got != protocol.Terrain_TERRAIN_CRATE {
			t.Fatalf("column %d: expected a hidden crate, got %v", x+1, got)
		}
		m.Start()
		player := m.Players[first]
		player.position = Position{X: int32(x), Y: 2}
		if _, reason := m.PlaceBomb(first, player.ID); reason != 0 {
			t.Fatal(reason)
		}
		advance(m, m.rules.BombFuseTicks+m.rules.BlastDurationTicks)
		if got := m.GetBoard().Cells[index]; got != want {
			t.Fatalf("column %d: got %v after destruction, want %v", x+1, got, want)
		}
	}

	invalid := strings.ReplaceAll(layout, "P", "S")
	if err := os.WriteFile(path, []byte(invalid), 0600); err != nil {
		t.Fatal(err)
	}
	if err := room.LoadMapDirectory(dir); err == nil || !strings.Contains(err.Error(), "0 spawn points") {
		t.Fatalf("S must never be treated as a spawn, got %v", err)
	}
}
