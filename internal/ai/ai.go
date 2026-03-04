package ai

import "context"

// Message represents a single message in a chat conversation.
type Message struct {
	Role    string // "system", "user", or "assistant"
	Content string
}

// ChatResponse holds the result of a chat completion call.
type ChatResponse struct {
	Content string
	Model   string
}

// Client defines the interface for interacting with an AI provider.
type Client interface {
	// Chat sends a slice of messages and returns the assistant's response.
	Chat(ctx context.Context, messages []Message) (*ChatResponse, error)

	// ChatWithModel is like Chat but allows overriding the model for a single call.
	ChatWithModel(ctx context.Context, model string, messages []Message) (*ChatResponse, error)

	// Provider returns the name of the AI backend (e.g. "perplexity", "mock").
	Provider() string
}
