package gamelogic

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type mapRotation struct {
	layouts []*fileLayout
	next    int
}

func loadMapRotation(dir string) (*mapRotation, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var numbers []uint64
	names := make(map[uint64]string)

	for _, entry := range entries {
		name := entry.Name()
		ext := filepath.Ext(name)
		if entry.IsDir() || !strings.EqualFold(ext, ".txt") {
			continue
		}

		stem := strings.TrimSuffix(name, ext)
		number, err := strconv.ParseUint(stem, 10, 64)
		if err != nil || number == 0 {
			return nil, fmt.Errorf("%s: expected a positive numeric filename such as 01.txt", name)
		}
		if previous, exists := names[number]; exists {
			return nil, fmt.Errorf("%s and %s both have map number %d", previous, name, number)
		}

		names[number] = name
		numbers = append(numbers, number)
	}

	if len(numbers) == 0 {
		return nil, fmt.Errorf("%s: no numbered .txt maps found", dir)
	}
	slices.Sort(numbers)

	// All map files share the same tile objects.
	tiles := NewMapTileFactory()

	rotation := &mapRotation{}
	for _, number := range numbers {
		path := filepath.Join(dir, names[number])
		layout, err := readFileLayout(path, tiles)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}

		builder := &fileMapBuilder{layout: layout}
		if _, err := NewMapDirector(builder).Construct(); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}

		summary := &crateSummaryVisitor{}
		layout.accept(summary)
		slog.Info("Map crates", "file", names[number],
			"empty", summary.empty,
			"bonuses", summary.bonuses,
			"penalties", summary.penalties)

		rotation.layouts = append(rotation.layouts, layout)
	}

	slog.Info("Map tiles shared", "maps", len(rotation.layouts),
		"cells", len(rotation.layouts)*mapWidth*mapHeight,
		"tiles", tiles.TileCount())
	return rotation, nil
}

func (r *mapRotation) currentBuilder() MapBuilder {
	return &fileMapBuilder{layout: r.layouts[r.next]}
}

func (r *mapRotation) advance() {
	r.next = (r.next + 1) % len(r.layouts)
}
