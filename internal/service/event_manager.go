package service

import (
	"context"
	"log"
	"sync"
	"time"

	"action_deck/internal/domain"
	"action_deck/internal/infrastructure/executor"
	"action_deck/internal/infrastructure/streamdeck"
)

type EventManager struct {
	device   streamdeck.StreamDeckDevice
	executor executor.CommandExecutor
	events   map[int]*eventHandler
	mu       sync.RWMutex
	ctx      context.Context
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

type eventHandler struct {
	position int
	key      *domain.Key
	action   *domain.Action
	ticker   *time.Ticker
	cancel   context.CancelFunc
}

func NewEventManager(device streamdeck.StreamDeckDevice, exec executor.CommandExecutor) *EventManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &EventManager{
		device:   device,
		executor: exec,
		events:   make(map[int]*eventHandler),
		ctx:      ctx,
		cancel:   cancel,
	}
}

func (em *EventManager) RegisterEvent(position int, key *domain.Key, action *domain.Action) {
	if action.Type != domain.ActionTypeEvent {
		return
	}

	em.mu.Lock()
	defer em.mu.Unlock()

	if existing, ok := em.events[position]; ok {
		existing.cancel()
		existing.ticker.Stop()
	}

	ctx, cancel := context.WithCancel(em.ctx)

	handler := &eventHandler{
		position: position,
		key:      key,
		action:   action,
		ticker:   time.NewTicker(time.Duration(action.Time) * time.Second),
		cancel:   cancel,
	}

	em.events[position] = handler

	em.wg.Add(1)
	go em.runEvent(ctx, handler)

	log.Printf("[EventManager] Registered event for position %d (interval: %ds)", position, action.Time)
}

func (em *EventManager) runEvent(ctx context.Context, handler *eventHandler) {
	defer em.wg.Done()
	defer handler.ticker.Stop()

	em.executeEventAction(handler)

	for {
		select {
		case <-ctx.Done():
			log.Printf("[EventManager] Event stopped for position %d", handler.position)
			return
		case <-handler.ticker.C:
			em.executeEventAction(handler)
		}
	}
}

func (em *EventManager) executeEventAction(handler *eventHandler) {
	output, err := em.executor.Execute(handler.action.Cmd)
	if err != nil {
		log.Printf("[EventManager] Event command failed for position %d: %v", handler.position, err)
		return
	}

	if handler.action.Output {
		if err := em.device.RenderKeyWithDynamicText(handler.position, handler.key, output); err != nil {
			log.Printf("[EventManager] Failed to render event output for position %d: %v", handler.position, err)
		}
	}
}

func (em *EventManager) StopEvent(position int) {
	em.mu.Lock()
	defer em.mu.Unlock()

	if handler, ok := em.events[position]; ok {
		handler.cancel()
		handler.ticker.Stop()
		delete(em.events, position)
		log.Printf("[EventManager] Stopped event for position %d", position)
	}
}

func (em *EventManager) StopAll() {
	log.Println("[EventManager] Stopping all events...")
	em.cancel()
	em.wg.Wait()

	em.mu.Lock()
	em.events = make(map[int]*eventHandler)
	em.ctx, em.cancel = context.WithCancel(context.Background())
	em.mu.Unlock()

	log.Println("[EventManager] All events stopped")
}
