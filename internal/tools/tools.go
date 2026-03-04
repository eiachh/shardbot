package tools

import "github.com/eiachh/shardbot/internal/ai"

// Handler processes a tool call and returns the result string.
type Handler func(args string) string

// Registry maps tool names to their definitions and handlers.
type Registry struct {
	defs     []ai.ToolDef
	handlers map[string]Handler
}

// NewRegistry creates an empty tool registry.
func NewRegistry() *Registry {
	return &Registry{
		handlers: make(map[string]Handler),
	}
}

// Register adds a tool definition and its corresponding handler.
func (r *Registry) Register(def ai.ToolDef, handler Handler) {
	r.defs = append(r.defs, def)
	r.handlers[def.Name] = handler
}

// ToolDefs returns all registered tool definitions.
func (r *Registry) ToolDefs() []ai.ToolDef {
	return r.defs
}

// Execute runs the handler for the named tool and returns its result.
// The second return value is false if no handler is registered for that name.
func (r *Registry) Execute(name, args string) (string, bool) {
	h, ok := r.handlers[name]
	if !ok {
		return "", false
	}
	return h(args), true
}
