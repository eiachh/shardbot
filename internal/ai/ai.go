package ai

import "context"

// ---------------------------------------------------------------------------
// Input items  (Responses API)
// ---------------------------------------------------------------------------

// InputItem represents a single element in the Responses API "input" array.
//
// Three flavours exist – only the relevant fields are populated for each:
//
//  1. Plain message          – Role + Content
//  2. function_call echo     – Type + ID + CallID + Name + Arguments
//  3. function_call_output   – Type + CallID + Output
type InputItem struct {
	// Plain-message fields (role is "user", "assistant", or "system").
	Role    string `json:"role,omitempty"`
	Content string `json:"content,omitempty"`

	// Discriminator for non-message items ("function_call" / "function_call_output").
	Type string `json:"type,omitempty"`

	// function_call fields (echoed from a previous response).
	ID        string `json:"id,omitempty"`
	CallID    string `json:"call_id,omitempty"`
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments,omitempty"`

	// function_call_output fields.
	Output string `json:"output,omitempty"`
}

// Convenience constructors for the most common item kinds.
func UserMsg(content string) InputItem      { return InputItem{Role: "user", Content: content} }
func AssistantMsg(content string) InputItem { return InputItem{Role: "assistant", Content: content} }
func SystemMsg(content string) InputItem    { return InputItem{Role: "system", Content: content} }

// FuncCallOutput creates an InputItem that carries a tool-execution result
// back into the next request.
func FuncCallOutput(callID, output string) InputItem {
	return InputItem{Type: "function_call_output", CallID: callID, Output: output}
}

// ---------------------------------------------------------------------------
// Tool definitions  (Responses API flat format)
// ---------------------------------------------------------------------------

// ToolDef describes a tool that the model may invoke.
type ToolDef struct {
	Type        string `json:"type"`        // always "function"
	Name        string `json:"name"`
	Description string `json:"description"`
	Parameters  any    `json:"parameters"`
}

// ---------------------------------------------------------------------------
// Function call result  (parsed from response output)
// ---------------------------------------------------------------------------

// FunctionCall represents a single function invocation the model requested.
type FunctionCall struct {
	ID        string // output-item ID
	CallID    string // links this call to the function_call_output
	Name      string // function name
	Arguments string // JSON-encoded arguments
}

// InputItem converts a FunctionCall into an InputItem so it can be echoed
// back in the next request's input array.
func (fc FunctionCall) InputItem() InputItem {
	return InputItem{
		Type:      "function_call",
		ID:        fc.ID,
		CallID:    fc.CallID,
		Name:      fc.Name,
		Arguments: fc.Arguments,
	}
}

// ---------------------------------------------------------------------------
// Response
// ---------------------------------------------------------------------------

// Usage holds token usage and cost information for a response.
type Usage struct {
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	TotalTokens  int64   `json:"total_tokens"`
	InputCost    float64 `json:"input_cost"`
	OutputCost   float64 `json:"output_cost"`
	TotalCost    float64 `json:"total_cost"`
	Currency     string  `json:"currency"`
}

// ErrorInfo holds error details when a response fails.
type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

// ChatResponse holds the result returned to callers.
type ChatResponse struct {
	Content string
	Model   string

	// FunctionCalls is non-empty when the model wants to invoke one or more
	// functions instead of producing a plain text response.
	FunctionCalls []FunctionCall

	// Usage contains token and cost information for the request.
	Usage *Usage

	// Error contains error details if the response failed.
	Error *ErrorInfo

	// RawRequestBody is the full JSON body that was sent to the AI provider.
	RawRequestBody []byte
	// RawResponseBody is the full JSON body that was received from the AI provider.
	RawResponseBody []byte
}

// ---------------------------------------------------------------------------
// Client interface
// ---------------------------------------------------------------------------

// Client defines the interface for interacting with an AI provider.
type Client interface {
	// Chat sends input items and returns the assistant's response.
	Chat(ctx context.Context, input []InputItem) (*ChatResponse, error)

	// ChatWithModel is like Chat but allows overriding the model for a single call.
	ChatWithModel(ctx context.Context, model string, input []InputItem) (*ChatResponse, error)

	// ChatWithTools sends input along with tool definitions the model may invoke.
	ChatWithTools(ctx context.Context, input []InputItem, tools []ToolDef) (*ChatResponse, error)

	// Provider returns the name of the AI backend (e.g. "perplexity", "mock").
	Provider() string
}
