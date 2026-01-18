package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"action_deck/internal/infrastructure/executor"
	"action_deck/internal/infrastructure/streamdeck"
	"action_deck/internal/service"
)

func main() {
	log.Println("Action Deck starting...")

	stubMode := flag.Bool("stub", false, "Run in stub mode (no real USB device)")
	flag.Parse()

	configPath := "deck.yaml"
	if flag.NArg() > 0 {
		configPath = flag.Arg(0)
	}

	var device streamdeck.StreamDeckDevice
	var exec executor.CommandExecutor

	if *stubMode {
		log.Println("Running in STUB mode")
		device = &streamdeck.StubStreamDeck{}
		exec = &executor.StubExecutor{}
	} else {
		log.Println("Running in REAL mode")
		realDevice, err := streamdeck.NewRealStreamDeck()
		if err != nil {
			log.Fatalf("Failed to initialize Stream Deck device: %v", err)
		}
		device = realDevice
		exec = executor.NewRealExecutor(30 * time.Second)
	}

	deckService, err := service.NewDeckService(configPath, device, exec)
	if err != nil {
		log.Fatalf("Failed to initialize deck: %v", err)
	}
	defer deckService.Close()

	log.Println("Deck loaded successfully")
	log.Printf("Total boards: %d", len(deckService.GetDeck().Deck.Boards))

	currentBoard := deckService.GetCurrentBoard()
	if currentBoard != nil {
		log.Printf("Current board: %s", currentBoard.Name)
		log.Printf("Keys in current board: %d", len(currentBoard.Keys))
	}

	if *stubMode {
		log.Println("Ready (stub mode - no real USB communication)")
		log.Println("Press Ctrl+C to exit")

		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		log.Println("\nShutting down...")
		return
	}

	log.Println("Ready - listening for key presses...")
	log.Println("Press Ctrl+C to exit")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := deckService.StartListening(); err != nil {
			log.Printf("Error while listening: %v", err)
		}
	}()

	<-sigChan

	log.Println("\nShutting down gracefully...")
}
