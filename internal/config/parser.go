package config

import (
	"fmt"
	"os"

	"action_deck/internal/domain"

	"gopkg.in/yaml.v3"
)

func LoadDeckConfig(filePath string) (*domain.Deck, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var deck domain.Deck
	if err := yaml.Unmarshal(data, &deck); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	if err := ValidateDeck(&deck); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	return &deck, nil
}
