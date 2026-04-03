package config

import (
	"fmt"
	"os"
)

// Config holds all application configuration values.
type Config struct {
	// PerplexityAPIKey is the API key used to authenticate with the Perplexity API.
	PerplexityAPIKey string

	// PerplexityBaseURL is the base URL for the Perplexity API.
	PerplexityBaseURL string

	// PerplexityModel is the model identifier to use for completions.
	PerplexityModel string

	// Instructions are system instructions for the model (optional).
	Instructions string

	// OrchestratorURL is the URL of the Modularis orchestrator (optional).
	// If set, capabilities will be fetched and registered as tools.
	OrchestratorURL string

	// AIProvider selects which AI backend to use ("perplexity" or "mock").
	AIProvider string

	// MsgLogDir is the directory where individual message files are saved.
	MsgLogDir string
}

// Load reads configuration from environment variables and returns a Config.
// It returns an error if any required variable is missing when using a real provider.
func Load() (*Config, error) {
	cfg := &Config{
		PerplexityAPIKey:  os.Getenv("PERPLEXITY_API_KEY"),
		PerplexityBaseURL: getEnvOrDefault("PERPLEXITY_BASE_URL", "https://api.perplexity.ai"),
		PerplexityModel:   getEnvOrDefault("PERPLEXITY_MODEL", "openai/gpt-5-mini"),
		Instructions:      os.Getenv("INSTRUCTIONS"),
		OrchestratorURL:   os.Getenv("ORCHESTRATOR_URL"),
		AIProvider:        getEnvOrDefault("AI_PROVIDER", "perplexity"),
		MsgLogDir:         getEnvOrDefault("MSG_LOG_DIR", "msg_logs"),
	}

	if cfg.AIProvider != "mock" && cfg.PerplexityAPIKey == "" {
		return nil, fmt.Errorf("PERPLEXITY_API_KEY environment variable is required when AI_PROVIDER is %q", cfg.AIProvider)
	}

	return cfg, nil
}

// getEnvOrDefault returns the value of the environment variable named by key,
// or fallback if the variable is unset or empty.
func getEnvOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
