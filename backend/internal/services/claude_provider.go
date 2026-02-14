package services

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// ClaudeProvider shells out to the Claude CLI to generate code.
type ClaudeProvider struct {
	cliPath string
}

// NewClaudeProvider creates a ClaudeProvider with the given CLI binary path.
func NewClaudeProvider(cliPath string) *ClaudeProvider {
	return &ClaudeProvider{cliPath: cliPath}
}

func (p *ClaudeProvider) GenerateCode(ctx context.Context, prompt string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, p.cliPath, "-p", "-", "--output-format", "text")
	cmd.Stdin = strings.NewReader(prompt)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("claude cli failed: %w: %s", err, stderr.String())
	}
	return stdout.String(), nil
}
