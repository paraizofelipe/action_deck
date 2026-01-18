package streamdeck

import (
	"fmt"
	"image"
	"log"

	"action_deck/internal/domain"
	"action_deck/internal/infrastructure/renderer"

	"rafaelmartins.com/p/streamdeck"
)

type RealStreamDeck struct {
	device             *streamdeck.Device
	renderer           *renderer.ImageRenderer
	handlers           map[int]func()
	registeredHandlers map[int]bool
}

func NewRealStreamDeck() (*RealStreamDeck, error) {
	devices, err := streamdeck.Enumerate()
	if err != nil {
		return nil, fmt.Errorf("failed to enumerate devices: %w", err)
	}

	if len(devices) == 0 {
		return nil, fmt.Errorf("no Stream Deck device found")
	}

	device := devices[0]
	log.Printf("[StreamDeck] Found device: %s (Serial: %s)", device.GetModelName(), device.GetSerialNumber())

	return &RealStreamDeck{
		device:             device,
		handlers:           make(map[int]func()),
		registeredHandlers: make(map[int]bool),
	}, nil
}

func (s *RealStreamDeck) Initialize() error {
	if err := s.device.Open(); err != nil {
		return fmt.Errorf("failed to open device: %w", err)
	}

	rect, err := s.device.GetKeyImageRectangle()
	if err != nil {
		return fmt.Errorf("failed to get key dimensions: %w", err)
	}

	s.renderer = renderer.NewImageRenderer(rect.Dx(), rect.Dy())

	if err := s.device.SetBrightness(100); err != nil {
		log.Printf("[StreamDeck] Warning: failed to set brightness: %v", err)
	}

	log.Printf("[StreamDeck] Initialized: %d keys, dimensions: %dx%d",
		s.device.GetKeyCount(), rect.Dx(), rect.Dy())

	return nil
}

func (s *RealStreamDeck) ClearDisplay() error {
	keyCount := s.device.GetKeyCount()
	for i := 0; i < int(keyCount); i++ {
		if err := s.ClearKey(i); err != nil {
			return fmt.Errorf("failed to clear key %d: %w", i, err)
		}
	}
	log.Println("Display cleared")
	return nil
}

func (s *RealStreamDeck) RenderKey(position int, key *domain.Key) error {
	return s.RenderKeyWithDynamicText(position, key, "")
}

func (s *RealStreamDeck) RenderKeyWithDynamicText(position int, key *domain.Key, dynamicText string) error {
	img, err := s.renderer.RenderKey(key, dynamicText)
	if err != nil {
		return fmt.Errorf("failed to render key image: %w", err)
	}

	keyID := streamdeck.KeyID(position + 1)
	if err := s.device.SetKeyImage(keyID, img); err != nil {
		return fmt.Errorf("failed to set key image: %w", err)
	}

	return nil
}

func (s *RealStreamDeck) ClearKey(position int) error {
	keyID := streamdeck.KeyID(position + 1)
	if err := s.device.ClearKey(keyID); err != nil {
		return fmt.Errorf("failed to clear key: %w", err)
	}
	return nil
}

func (s *RealStreamDeck) RegisterKeyHandler(position int, handler func()) error {
	s.handlers[position] = handler

	if s.registeredHandlers[position] {
		return nil
	}

	keyID := streamdeck.KeyID(position + 1)

	if err := s.device.AddKeyHandler(keyID, func(d *streamdeck.Device, k *streamdeck.Key) error {
		log.Printf("[StreamDeck] Key %d pressed", position)
		k.WaitForRelease()
		log.Printf("[StreamDeck] Key %d released", position)

		if h, ok := s.handlers[position]; ok {
			h()
		}

		return nil
	}); err != nil {
		return fmt.Errorf("failed to add key handler: %w", err)
	}

	s.registeredHandlers[position] = true
	return nil
}

func (s *RealStreamDeck) StartListening() error {
	log.Println("[StreamDeck] Starting event listener...")
	if err := s.device.Listen(nil); err != nil {
		return fmt.Errorf("failed to listen for events: %w", err)
	}
	return nil
}

func (s *RealStreamDeck) WaitForKeyPress() (int, error) {
	return -1, fmt.Errorf("use StartListening instead")
}

func (s *RealStreamDeck) Close() error {
	log.Println("[StreamDeck] Closing device")
	if s.device != nil {
		return s.device.Close()
	}
	return nil
}

func (s *RealStreamDeck) GetDevice() *streamdeck.Device {
	return s.device
}

func (s *RealStreamDeck) SetKeyImage(position int, img image.Image) error {
	keyID := streamdeck.KeyID(position + 1)
	return s.device.SetKeyImage(keyID, img)
}
