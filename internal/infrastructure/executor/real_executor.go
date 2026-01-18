package executor

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os/exec"
	"strings"
	"time"
)

type RealExecutor struct {
	timeout time.Duration
}

func NewRealExecutor(timeout time.Duration) *RealExecutor {
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	return &RealExecutor{timeout: timeout}
}

func (e *RealExecutor) Execute(cmd string) (string, error) {
	log.Printf("[Executor] Executing: %s", cmd)

	ctx, cancel := context.WithTimeout(context.Background(), e.timeout)
	defer cancel()

	if strings.TrimSpace(cmd) == "" {
		return "", fmt.Errorf("empty command")
	}

	command := exec.CommandContext(ctx, "sh", "-c", cmd)

	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr

	err := command.Run()

	output := strings.TrimSpace(stdout.String())

	if err != nil {
		stderrStr := strings.TrimSpace(stderr.String())
		log.Printf("[Executor] Command failed: %v (stderr: %s)", err, stderrStr)
		return output, fmt.Errorf("command failed: %w", err)
	}

	log.Printf("[Executor] Output: %s", output)
	return output, nil
}
