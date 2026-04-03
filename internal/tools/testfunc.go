package tools

import (
	"fmt"

	"github.com/eiachh/shardbot/internal/ai"
)

// RegisterTestFunc1 registers the testFunc1 tool with the given registry (legacy).
func RegisterTestFunc1(r *Registry) {
	def := ai.ToolDef{
		Type:        "function",
		Name:        "testFunc1",
		Description: "A test function that returns a fixed result.",
		Parameters: map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		},
	}

	r.Register(def, func(args string) string {
		fmt.Println("function is used")
		return "ASD"
	})
}

// RegisterTestFunc1Manager registers the testFunc1 tool with the Manager.
func RegisterTestFunc1Manager(m *Manager) {
	def := ai.ToolDef{
		Type:        "function",
		Name:        "testFunc1",
		Description: "A test function that returns a fixed result.",
		Parameters: map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		},
	}

	m.RegisterInternal("testFunc1", def, func(args string) string {
		fmt.Println("function is used")
		return "ASD"
	})
}
