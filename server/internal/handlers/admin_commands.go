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

// SequenceExpression interpretuoja kelių išraiškų seką.
type SequenceExpression struct {
	expressions []AdminExpression
}

func (e *SequenceExpression) Interpret(room *Room) string {
	results := make([]string, 0, len(e.expressions))

	for _, expression := range e.expressions {
		results = append(results, expression.Interpret(room))
	}

	return strings.Join(results, "\n\n")
}

// parseSingleAdminCommand paverčia vieną komandą į išraiškos objektą.
func parseSingleAdminCommand(input string) (AdminExpression, error) {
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


// ParseAdminCommand paverčia vieną komandą arba komandų seką į išraišką.
func ParseAdminCommand(input string) (AdminExpression, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, fmt.Errorf("empty admin command")
	}

	commands := strings.Split(input, ";")

	if len(commands) == 1 {
		return parseSingleAdminCommand(commands[0])
	}

	sequence := &SequenceExpression{
		expressions: make([]AdminExpression, 0, len(commands)),
	}

	for _, command := range commands {
		if strings.TrimSpace(command) == "" {
			return nil, fmt.Errorf("empty command in sequence")
		}

		expression, err := parseSingleAdminCommand(command)
		if err != nil {
			return nil, err
		}

		sequence.expressions = append(sequence.expressions, expression)
	}

	return sequence, nil
}