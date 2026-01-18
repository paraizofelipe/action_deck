package service

import (
	"fmt"
	"log"

	"action_deck/internal/config"
	"action_deck/internal/domain"
	"action_deck/internal/infrastructure/executor"
	"action_deck/internal/infrastructure/streamdeck"
)

type DeckService struct {
	deck         *domain.Deck
	currentBoard int
	device       streamdeck.StreamDeckDevice
	executor     executor.CommandExecutor
	eventManager *EventManager
}

func NewDeckService(configPath string, device streamdeck.StreamDeckDevice, exec executor.CommandExecutor) (*DeckService, error) {
	deck, err := config.LoadDeckConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	if err := device.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize device: %w", err)
	}

	if err := device.ClearDisplay(); err != nil {
		return nil, fmt.Errorf("failed to clear display: %w", err)
	}

	eventManager := NewEventManager(device, exec)

	service := &DeckService{
		deck:         deck,
		currentBoard: 0,
		device:       device,
		executor:     exec,
		eventManager: eventManager,
	}

	if err := service.renderCurrentBoard(); err != nil {
		return nil, fmt.Errorf("failed to render initial board: %w", err)
	}

	if err := service.setupKeyHandlers(); err != nil {
		return nil, fmt.Errorf("failed to setup key handlers: %w", err)
	}

	return service, nil
}

func (s *DeckService) GetDeck() *domain.Deck {
	return s.deck
}

func (s *DeckService) GetCurrentBoard() *domain.Board {
	if s.currentBoard < 0 || s.currentBoard >= len(s.deck.Deck.Boards) {
		return nil
	}
	return &s.deck.Deck.Boards[s.currentBoard]
}

func (s *DeckService) NavigateToBoard(index int) error {
	if index < 0 || index >= len(s.deck.Deck.Boards) {
		return fmt.Errorf("board index %d is out of range", index)
	}

	log.Printf("[DeckService] Navigating from board %d to board %d", s.currentBoard, index)

	s.eventManager.StopAll()

	if err := s.device.ClearDisplay(); err != nil {
		log.Printf("[DeckService] Warning: failed to clear display: %v", err)
	}

	s.currentBoard = index

	if err := s.renderCurrentBoard(); err != nil {
		return err
	}

	return s.setupKeyHandlers()
}

func (s *DeckService) renderCurrentBoard() error {
	board := s.GetCurrentBoard()
	if board == nil {
		return fmt.Errorf("no current board to render")
	}

	log.Printf("[DeckService] Rendering board: %s (%d keys)", board.Name, len(board.Keys))

	for i, key := range board.Keys {
		if err := s.device.RenderKey(i, &key); err != nil {
			return fmt.Errorf("failed to render key %d: %w", i, err)
		}
	}

	return nil
}

func (s *DeckService) setupKeyHandlers() error {
	board := s.GetCurrentBoard()
	if board == nil {
		return fmt.Errorf("no current board")
	}

	for i, key := range board.Keys {
		if key.Action == nil {
			continue
		}

		position := i
		keyRef := key

		switch key.Action.Type {
		case domain.ActionTypePress:
			if err := s.device.RegisterKeyHandler(position, func() {
				s.handlePressAction(position, &keyRef)
			}); err != nil {
				return fmt.Errorf("failed to register press handler for key %d: %w", position, err)
			}

		case domain.ActionTypeEvent:
			s.eventManager.RegisterEvent(position, &keyRef, keyRef.Action)

		case domain.ActionTypeNavigation:
			if err := s.device.RegisterKeyHandler(position, func() {
				s.handleNavigationAction(position, &keyRef)
			}); err != nil {
				return fmt.Errorf("failed to register navigation handler for key %d: %w", position, err)
			}
		}
	}

	return nil
}

func (s *DeckService) handlePressAction(position int, key *domain.Key) {
	log.Printf("[DeckService] Executing press action for key %d: %s", position, key.Action.Cmd)

	_, err := s.executor.Execute(key.Action.Cmd)
	if err != nil {
		log.Printf("[DeckService] Press action failed: %v", err)
	}
}

func (s *DeckService) handleNavigationAction(position int, key *domain.Key) {
	targetBoard := key.Action.Board
	log.Printf("[DeckService] Navigation action from key %d to board %d", position, targetBoard)

	if err := s.NavigateToBoard(targetBoard); err != nil {
		log.Printf("[DeckService] Navigation failed: %v", err)
	}
}

func (s *DeckService) StartListening() error {
	log.Println("[DeckService] Starting to listen for key events...")
	return s.device.StartListening()
}

func (s *DeckService) Close() error {
	log.Println("[DeckService] Shutting down...")
	s.eventManager.StopAll()
	return s.device.Close()
}
