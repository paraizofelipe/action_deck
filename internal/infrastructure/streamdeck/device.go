package streamdeck

import (
	"log"

	"action_deck/internal/domain"
)

type StreamDeckDevice interface {
	Initialize() error
	ClearDisplay() error
	RenderKey(position int, key *domain.Key) error
	RenderKeyWithDynamicText(position int, key *domain.Key, dynamicText string) error
	RegisterKeyHandler(position int, handler func()) error
	StartListening() error
	Close() error
}

type StubStreamDeck struct{}

func (s *StubStreamDeck) Initialize() error {
	log.Println("[StreamDeck] Initialize (stub)")
	return nil
}

func (s *StubStreamDeck) ClearDisplay() error {
	log.Println("[STUB] ClearDisplay called")
	return nil
}

func (s *StubStreamDeck) RenderKey(position int, key *domain.Key) error {
	log.Printf("[StreamDeck] RenderKey at position %d (stub)", position)
	if key.Label != nil {
		log.Printf("  - Label: %s (%s)", key.Label.Text, key.Label.Location)
	}
	if key.Icon != nil {
		log.Printf("  - Icon: %s (size: %d)", key.Icon.Src, key.Icon.Size)
	}
	return nil
}

func (s *StubStreamDeck) RenderKeyWithDynamicText(position int, key *domain.Key, dynamicText string) error {
	log.Printf("[StreamDeck] RenderKeyWithDynamicText at position %d (stub)", position)
	if dynamicText != "" {
		log.Printf("  - Dynamic Text: %s", dynamicText)
	}
	return nil
}

func (s *StubStreamDeck) RegisterKeyHandler(position int, handler func()) error {
	log.Printf("[StreamDeck] RegisterKeyHandler for position %d (stub)", position)
	return nil
}

func (s *StubStreamDeck) StartListening() error {
	log.Println("[StreamDeck] StartListening (stub)")
	return nil
}

func (s *StubStreamDeck) Close() error {
	log.Println("[StreamDeck] Close (stub)")
	return nil
}
