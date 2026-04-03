package tools

import (
	"encoding/json"
	"fmt"

	"github.com/eiachh/Modularis/pkg/client"
	"github.com/eiachh/shardbot/internal/ai"
)

// ModularisRegistry wraps a modularis client and provides tools from orchestrator capabilities.
type ModularisRegistry struct {
	Client       *client.Client
	Orchestrator string
}

// NewModularisRegistry creates a new registry that fetches capabilities from the orchestrator.
func NewModularisRegistry(orchestratorURL string) *ModularisRegistry {
	return &ModularisRegistry{
		Client:       client.New(orchestratorURL),
		Orchestrator: orchestratorURL,
	}
}

// FetchAndRegisterCapabilities fetches capabilities from the orchestrator and registers them
// as tools in the given registry. Returns the list of registered capability names.
func (m *ModularisRegistry) FetchAndRegisterCapabilities(registry *Registry) ([]string, error) {
	caps, err := m.Client.GetCapabilities()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch capabilities from orchestrator: %w", err)
	}

	var registered []string
	for _, cap := range caps {
		// Create a tool definition from the capability
		toolDef := ai.ToolDef{
			Type:        "function",
			Name:        fmt.Sprintf("%s_%s", cap.AgentName, cap.FunctionName),
			Description: fmt.Sprintf("Invoke %s.%s on the orchestrator", cap.AgentName, cap.FunctionName),
			Parameters:  cap.Schema,
		}

		// Create handler that invokes the capability
		handler := m.createHandler(cap.AgentName, cap.FunctionName)

		registry.Register(toolDef, handler)
		registered = append(registered, toolDef.Name)
	}

	return registered, nil
}

// createHandler returns a handler function that invokes the capability on the orchestrator.
func (m *ModularisRegistry) createHandler(agentName, functionName string) Handler {
	return func(args string) string {
		// Parse and validate the args
		var argsJSON json.RawMessage
		if err := json.Unmarshal([]byte(args), &argsJSON); err != nil {
			return fmt.Sprintf(`{"error": "invalid arguments: %v"}`, err)
		}

		// Create invoke command
		cmd := client.InvokeCommand{
			AgentName:    agentName,
			FunctionName: functionName,
			Args:         argsJSON,
		}

		// Invoke the capability
		resp, err := m.Client.Invoke(cmd)
		if err != nil {
			return fmt.Sprintf(`{"error": "invoke failed: %v"}`, err)
		}

		if !resp.Success {
			return fmt.Sprintf(`{"error": "%s"}`, resp.Error)
		}

		// Get the result (blocking call)
		result, err := m.Client.GetInvokeResult(resp.InvocationID)
		if err != nil {
			return fmt.Sprintf(`{"error": "failed to get result: %v"}`, err)
		}

		if !result.Success {
			return fmt.Sprintf(`{"error": "%s"}`, result.Error)
		}

		// Return the result as a string
		return string(result.Result)
	}
}

// GetClient returns the underlying modularis client for direct access if needed.
func (m *ModularisRegistry) GetClient() *client.Client {
	return m.Client
}
