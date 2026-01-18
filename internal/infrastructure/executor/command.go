package executor

import (
	"log"
)

type CommandExecutor interface {
	Execute(cmd string) (string, error)
}

type StubExecutor struct{}

func (e *StubExecutor) Execute(cmd string) (string, error) {
	log.Printf("[Executor] Execute: %s (stub - not executing)", cmd)
	return "stub output", nil
}
