package config

import (
	"fmt"

	"action_deck/internal/domain"
)

func ValidateDeck(deck *domain.Deck) error {
	if len(deck.Deck.Boards) == 0 {
		return fmt.Errorf("deck must have at least one board")
	}

	for i, board := range deck.Deck.Boards {
		if err := validateBoard(&board, i, len(deck.Deck.Boards)); err != nil {
			return fmt.Errorf("board[%d]: %w", i, err)
		}
	}

	return nil
}

func validateBoard(board *domain.Board, index int, totalBoards int) error {
	if board.Name == "" {
		return fmt.Errorf("board name is required")
	}

	for j, key := range board.Keys {
		if err := validateKey(&key, j, totalBoards); err != nil {
			return fmt.Errorf("key[%d]: %w", j, err)
		}
	}

	return nil
}

func validateKey(key *domain.Key, index int, totalBoards int) error {
	if key.Label != nil {
		if err := validateLabelLocation(key.Label.Location); err != nil {
			return err
		}
	}

	if key.Action == nil {
		return nil
	}

	return validateAction(key.Action, totalBoards)
}

func validateAction(action *domain.Action, totalBoards int) error {
	switch action.Type {
	case domain.ActionTypePress:
		if action.Cmd == "" {
			return fmt.Errorf("press action requires cmd field")
		}
	case domain.ActionTypeEvent:
		if action.Cmd == "" {
			return fmt.Errorf("event action requires cmd field")
		}
		if action.Time <= 0 {
			return fmt.Errorf("event action requires time > 0")
		}
	case domain.ActionTypeNavigation:
		if action.Board < 0 || action.Board >= totalBoards {
			return fmt.Errorf("navigation action board index %d is out of range [0, %d)", action.Board, totalBoards)
		}
	case "":
		return fmt.Errorf("action type is required")
	default:
		return fmt.Errorf("invalid action type: %s (must be press, event, or navigation)", action.Type)
	}

	return nil
}

func validateLabelLocation(location domain.LabelLocation) error {
	switch location {
	case domain.LabelLocationTop, domain.LabelLocationCenter, domain.LabelLocationBottom, "":
		return nil
	default:
		return fmt.Errorf("invalid label location: %s (must be top, center, or bottom)", location)
	}
}
