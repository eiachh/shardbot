package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/eiachh/Modularis/pkg/agent"
	"github.com/eiachh/shardbot/internal/ai"
	"github.com/eiachh/shardbot/internal/tools"
)

// ShardbotAgent wraps the AI client as a Modularis agent capability.
// It exposes a "process_message" capability that forwards messages to the AI model
// and returns the response. The AI can call other capabilities (like echoRespond)
// during processing.
type ShardbotAgent struct {
	orchestratorURL string
	aiClient        ai.Client
	toolMgr         *tools.Manager
	agentName       string
}

// NewShardbotAgent creates a new agent that exposes the AI as a capability.
func NewShardbotAgent(orchestratorURL string, aiClient ai.Client, toolMgr *tools.Manager) *ShardbotAgent {
	return &ShardbotAgent{
		orchestratorURL: orchestratorURL,
		aiClient:        aiClient,
		toolMgr:         toolMgr,
		agentName:       "shardbot",
	}
}

// Start connects to the orchestrator and registers the process_message capability.
// Returns the agent ID and blocks until the connection is closed.
func (s *ShardbotAgent) Start() (string, error) {
	// Create the agent provider
	ag := agent.New(s.orchestratorURL, s.agentName, 30*time.Second)

	// Define the schema for process_message capability
	schema := json.RawMessage(`{
		"type": "object",
		"properties": {
			"requestmsg": {
				"type": "string",
				"description": "The message to send to the AI model"
			}
		},
		"required": ["requestmsg"]
	}`)

	// Add the capability with a handler
	ag.AddCapabilityWithHandler("process_message", schema, s.handleProcessMessage)

	// Connect and register
	agentID, invocations, closed, err := ag.Connect()
	if err != nil {
		return "", fmt.Errorf("failed to connect agent: %w", err)
	}

	log.Printf("Shardbot agent registered with ID: %s", agentID)

	// Handle invocations (fire-and-forget mode, though we use handler for request-response)
	go func() {
		for {
			select {
			case inv := <-invocations:
				log.Printf("Received fire-and-forget invocation: %s", inv.Name)
			case <-closed:
				log.Println("Agent connection closed")
				return
			}
		}
	}()

	return agentID, nil
}

// handleProcessMessage is the handler for the process_message capability.
// It sends the message to the AI model, handles any tool calls, and returns the result.
func (s *ShardbotAgent) handleProcessMessage(args json.RawMessage) json.RawMessage {
	// Parse the request
	var req struct {
		RequestMsg string `json:"requestmsg"`
	}
	if err := json.Unmarshal(args, &req); err != nil {
		result, _ := json.Marshal(map[string]string{"error": fmt.Sprintf("invalid args: %v", err)})
		return result
	}

	log.Printf("Processing message: %s", req.RequestMsg)

	// Create the conversation input
	input := []ai.InputItem{
		ai.UserMsg(req.RequestMsg),
	}

	ctx := context.Background()

	// Get all tools (refreshes capabilities automatically)
	allTools, err := s.toolMgr.AllTools()
	if err != nil {
		log.Printf("Warning: failed to refresh capabilities: %v", err)
		allTools, _ = s.toolMgr.AllTools()
	}

	// Call the AI model with tools
	resp, err := s.aiClient.ChatWithTools(ctx, input, allTools)
	if err != nil {
		result, _ := json.Marshal(map[string]string{"error": fmt.Sprintf("AI call failed: %v", err)})
		return result
	}

	// Handle tool calls if any
	for len(resp.FunctionCalls) > 0 {
		log.Printf("AI requested %d tool call(s)", len(resp.FunctionCalls))

		// Execute each tool call
		for _, fc := range resp.FunctionCalls {
			log.Printf("  → calling %s(%s)", fc.Name, fc.Arguments)

			result, ok := s.toolMgr.Execute(fc.Name, fc.Arguments)
			if !ok {
				result = fmt.Sprintf(`{"error": "unknown tool %q"}`, fc.Name)
			}

			log.Printf("  ← result: %s", result)

			// Echo the function_call back and append our output
			input = append(input, fc.InputItem())
			input = append(input, ai.FuncCallOutput(fc.CallID, result))
		}

		// Get updated tools and call again
		allTools, err = s.toolMgr.AllTools()
		if err != nil {
			log.Printf("Warning: failed to refresh capabilities: %v", err)
			allTools, _ = s.toolMgr.AllTools()
		}

		resp, err = s.aiClient.ChatWithTools(ctx, input, allTools)
		if err != nil {
			result, _ := json.Marshal(map[string]string{"error": fmt.Sprintf("AI call failed: %v", err)})
			return result
		}
	}

	// Return the final response
	result := map[string]string{
		"response": resp.Content,
		"model":    resp.Model,
	}

	if resp.Usage != nil {
		result["usage"] = fmt.Sprintf("tokens: %d in / %d out, cost: $%.4f",
			resp.Usage.InputTokens, resp.Usage.OutputTokens, resp.Usage.TotalCost)
	}

	resultJSON, _ := json.Marshal(result)
	log.Printf("Final response: %s", resp.Content)
	return resultJSON
}
