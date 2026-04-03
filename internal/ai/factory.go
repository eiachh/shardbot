package ai

import (
	"fmt"

	"github.com/eiachh/shardbot/internal/config"
)

// NewClient is a factory function that returns the appropriate Client
// implementation based on the loaded configuration.
func NewClient(cfg *config.Config) (Client, error) {
	switch cfg.AIProvider {
	case "perplexity":
		return NewPerplexityClient(cfg.PerplexityAPIKey, cfg.PerplexityBaseURL, cfg.PerplexityModel, cfg.Instructions), nil
	case "mock":
		return NewMockClient(), nil
	default:
		return nil, fmt.Errorf("unknown AI provider: %q", cfg.AIProvider)
	}
}
