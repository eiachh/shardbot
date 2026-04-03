package tools

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/eiachh/Modularis/pkg/client"
	"github.com/eiachh/shardbot/internal/ai"
)

// ToolSource identifies where a tool comes from.
type ToolSource int

const (
	// SourceInternal tools are registered directly in code.
	SourceInternal ToolSource = iota
	// SourceCapability tools are fetched from the Modularis orchestrator.
	SourceCapability
)

// ToolInfo holds metadata about a registered tool.
type ToolInfo struct {
	Def    ai.ToolDef
	Source ToolSource
	// Handler is used for internal tools
	Handler Handler
	// Capability info for modularis tools
	AgentName    string
	FunctionName string
}

// Manager manages both internal tools and modularis capabilities.
// The model sees all tools as a flat list, but internally we track the source
// for proper dispatch.
type Manager struct {
	mu           sync.RWMutex
	internal     map[string]ToolInfo
	capabilities map[string]ToolInfo
	// modularis client (nil if not configured)
	modularis *ModularisRegistry
}

// NewManager creates a new tool manager.
func NewManager() *Manager {
	return &Manager{
		internal:     make(map[string]ToolInfo),
		capabilities: make(map[string]ToolInfo),
	}
}

// SetModularis configures the modularis registry for capability fetching.
func (m *Manager) SetModularis(mr *ModularisRegistry) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.modularis = mr
}

// RegisterInternal adds an internal tool to the manager.
func (m *Manager) RegisterInternal(name string, def ai.ToolDef, handler Handler) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.internal[name] = ToolInfo{
		Def:     def,
		Source:  SourceInternal,
		Handler: handler,
	}
}

// RefreshCapabilities fetches the latest capabilities from the orchestrator.
// This should be called before each model interaction to get runtime-registered capabilities.
func (m *Manager) RefreshCapabilities() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.modularis == nil {
		// No orchestrator configured, clear capabilities
		m.capabilities = make(map[string]ToolInfo)
		return nil
	}

	caps, err := m.modularis.Client.GetCapabilities()
	if err != nil {
		return fmt.Errorf("failed to fetch capabilities: %w", err)
	}

	// Build new capability map
	newCaps := make(map[string]ToolInfo)
	for _, cap := range caps {
		name := fmt.Sprintf("%s_%s", cap.AgentName, cap.FunctionName)
		newCaps[name] = ToolInfo{
			Def: ai.ToolDef{
				Type:        "function",
				Name:        name,
				Description: fmt.Sprintf("Invoke %s.%s on the orchestrator", cap.AgentName, cap.FunctionName),
				Parameters:  cap.Schema,
			},
			Source:       SourceCapability,
			AgentName:    cap.AgentName,
			FunctionName: cap.FunctionName,
		}
	}

	m.capabilities = newCaps
	return nil
}

// AllTools returns all tool definitions (internal + capabilities) as a flat list.
// This refreshes capabilities first to ensure we have the latest runtime-registered tools.
func (m *Manager) AllTools() ([]ai.ToolDef, error) {
	// Refresh capabilities before returning tools
	if err := m.RefreshCapabilities(); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	allTools := make([]ai.ToolDef, 0, len(m.internal)+len(m.capabilities))

	// Add internal tools
	for _, info := range m.internal {
		allTools = append(allTools, info.Def)
	}

	// Add capability tools
	for _, info := range m.capabilities {
		allTools = append(allTools, info.Def)
	}

	return allTools, nil
}

// Execute runs the appropriate handler for the named tool.
// It dispatches to internal handlers or the modularis orchestrator based on tool source.
func (m *Manager) Execute(name string, args string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Check internal tools first
	if info, ok := m.internal[name]; ok {
		if info.Handler != nil {
			return info.Handler(args), true
		}
		return `{"error": "internal tool has no handler"}`, true
	}

	// Check capability tools
	if info, ok := m.capabilities[name]; ok {
		return m.executeCapability(info, args), true
	}

	return "", false
}

// executeCapability invokes a capability on the modularis orchestrator.
func (m *Manager) executeCapability(info ToolInfo, args string) string {
	if m.modularis == nil {
		return `{"error": "modularis not configured"}`
	}

	// Parse and validate the args
	var argsJSON json.RawMessage
	if err := json.Unmarshal([]byte(args), &argsJSON); err != nil {
		return fmt.Sprintf(`{"error": "invalid arguments: %v"}`, err)
	}

	// Create invoke command
	cmd := client.InvokeCommand{
		AgentName:    info.AgentName,
		FunctionName: info.FunctionName,
		Args:         argsJSON,
	}

	// Invoke the capability
	resp, err := m.modularis.Client.Invoke(cmd)
	if err != nil {
		return fmt.Sprintf(`{"error": "invoke failed: %v"}`, err)
	}

	if !resp.Success {
		return fmt.Sprintf(`{"error": "%s"}`, resp.Error)
	}

	// Get the result (blocking call)
	result, err := m.modularis.Client.GetInvokeResult(resp.InvocationID)
	if err != nil {
		return fmt.Sprintf(`{"error": "failed to get result: %v"}`, err)
	}

	if !result.Success {
		return fmt.Sprintf(`{"error": "%s"}`, result.Error)
	}

	// Return the result as a string
	return string(result.Result)
}

// ListTools returns a human-readable list of all registered tools for debugging.
func (m *Manager) ListTools() ([]string, []string) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	internal := make([]string, 0, len(m.internal))
	for name := range m.internal {
		internal = append(internal, name)
	}

	capabilities := make([]string, 0, len(m.capabilities))
	for name := range m.capabilities {
		capabilities = append(capabilities, name)
	}

	return internal, capabilities
}
