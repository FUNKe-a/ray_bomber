package handlers

import (
	"fmt"
	"strings"
)

// AdminExpression apibrėžia administratoriaus komandų interpretavimo sąsają.
type AdminExpression interface {
	Interpret(room *Room) string
}

// HelpExpression interpretuoja help komandą.
type HelpExpression struct{}

func (e *HelpExpression) Interpret(room *Room) string {
	return strings.Join([]string{
		"Available commands:",
		"help    - show available commands",
		"status  - show current room status",
		"players - show connected players",
	}, "\n")
}

// StatusExpression interpretuoja status komandą.
type StatusExpression struct{}

func (e *StatusExpression) Interpret(room *Room) string {
	status := fmt.Sprintf(
		"Room status: %s\nPlayers connected: %d",
		room.state.name(),
		len(room.lobby.Members),
	)

	if room.match != nil {
		status += fmt.Sprintf(
			"\nCurrent match ID: %d",
			room.match.GetId(),
		)
	}

	return status
}

// PlayersExpression interpretuoja players komandą.
type PlayersExpression struct{}

func (e *PlayersExpression) Interpret(room *Room) string {
	if len(room.lobby.Members) == 0 {
		return "No players connected."
	}

	var result strings.Builder
	result.WriteString("Connected players:\n")

	for _, player := range room.lobby.Members {
		result.WriteString(fmt.Sprintf(
			"ID: %d | Name: %s | Ready: %t\n",
			player.GetId(),
			player.GetUsername(),
			player.GetIsReady(),
		))
	}

	return strings.TrimSpace(result.String())
}

// ParseAdminCommand paverčia tekstinę komandą į jos išraiškos objektą.
func ParseAdminCommand(input string) (AdminExpression, error) {
	switch strings.ToLower(strings.TrimSpace(input)) {
	case "help":
		return &HelpExpression{}, nil

	case "status":
		return &StatusExpression{}, nil

	case "players":
		return &PlayersExpression{}, nil

	default:
		return nil, fmt.Errorf("unknown command: %s", input)
	}
}