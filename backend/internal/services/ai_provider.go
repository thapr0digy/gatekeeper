package services

import "context"

// AIProvider abstracts AI code generation backends.
type AIProvider interface {
	GenerateCode(ctx context.Context, prompt string) (string, error)
}
