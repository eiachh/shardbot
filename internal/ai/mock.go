package ai

import (
	"context"
	"encoding/json"
)

// MockClient is a no-op implementation of Client used for testing and development.
// It produces responses that mirror the Responses API JSON shape.
type MockClient struct{}

// NewMockClient creates a new MockClient.
func NewMockClient() *MockClient {
	return &MockClient{}
}

// Chat returns a simple text response.
func (m *MockClient) Chat(ctx context.Context, input []InputItem) (*ChatResponse, error) {
	return m.doChat("mock", input, nil)
}

// ChatWithModel returns a simple text response using the given model name.
func (m *MockClient) ChatWithModel(ctx context.Context, model string, input []InputItem) (*ChatResponse, error) {
	return m.doChat(model, input, nil)
}

// ChatWithTools simulates tool-calling behaviour.
func (m *MockClient) ChatWithTools(ctx context.Context, input []InputItem, tools []ToolDef) (*ChatResponse, error) {
	return m.doChat("mock", input, tools)
}

// doChat contains the shared mock logic.
func (m *MockClient) doChat(model string, input []InputItem, tools []ToolDef) (*ChatResponse, error) {
	reqBody := map[string]any{
		"model": model,
		"input": input,
	}
	if len(tools) > 0 {
		reqBody["tools"] = tools
	}
	rawRequest, _ := json.MarshalIndent(reqBody, "", "  ")

	last := input[len(input)-1]

	// When the last item is a function_call_output, produce a text reply.
	if last.Type == "function_call_output" {
		return m.textResponse(model, "The tool returned: "+last.Output, rawRequest)
	}

	// When tools are registered and a user message is pending, simulate a function call.
	if len(tools) > 0 && last.Role == "user" {
		fc := FunctionCall{
			ID:        "mock-fc-id",
			CallID:    "mock-call-001",
			Name:      tools[0].Name,
			Arguments: "{}",
		}
		return m.funcCallResponse(model, fc, rawRequest)
	}

	// Default: plain text reply.
	return m.textResponse(model, "mock-response", rawRequest)
}

func (m *MockClient) textResponse(model, content string, rawRequest []byte) (*ChatResponse, error) {
	respBody := map[string]any{
		"id":    "mock-resp-id",
		"model": model,
		"output": []map[string]any{{
			"type": "message",
			"id":   "mock-msg-id",
			"role": "assistant",
			"content": []map[string]any{{
				"type": "output_text",
				"text": content,
			}},
		}},
		"status": "completed",
	}
	rawResponse, _ := json.MarshalIndent(respBody, "", "  ")

	return &ChatResponse{
		Content:         content,
		Model:           model,
		RawRequestBody:  rawRequest,
		RawResponseBody: rawResponse,
	}, nil
}

func (m *MockClient) funcCallResponse(model string, fc FunctionCall, rawRequest []byte) (*ChatResponse, error) {
	respBody := map[string]any{
		"id":    "mock-resp-id",
		"model": model,
		"output": []map[string]any{{
			"type":      "function_call",
			"id":        fc.ID,
			"call_id":   fc.CallID,
			"name":      fc.Name,
			"arguments": fc.Arguments,
		}},
		"status": "completed",
	}
	rawResponse, _ := json.MarshalIndent(respBody, "", "  ")

	return &ChatResponse{
		Model:           model,
		FunctionCalls:   []FunctionCall{fc},
		RawRequestBody:  rawRequest,
		RawResponseBody: rawResponse,
	}, nil
}

// Provider returns "mock".
func (m *MockClient) Provider() string {
	return "mock"
}
