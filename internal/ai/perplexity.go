package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Hardcoded request parameters (can be made configurable later).
const (
	defaultLanguagePreference = "en"
	defaultMaxOutputTokens    = 1000
	defaultMaxSteps           = 5
)

// PerplexityClient is the real implementation of Client backed by the Perplexity API.
type PerplexityClient struct {
	apiKey        string
	baseURL       string
	model         string
	instructions  string // System instructions for the model
	http          *http.Client
}

// NewPerplexityClient creates a new PerplexityClient.
func NewPerplexityClient(apiKey, baseURL, model, instructions string) *PerplexityClient {
	return &PerplexityClient{
		apiKey:       apiKey,
		baseURL:      baseURL,
		model:        model,
		instructions: instructions,
		http:         &http.Client{},
	}
}

// --- Perplexity Responses API request / response structures ---

type responsesRequest struct {
	Model             string      `json:"model"`
	Instructions      string      `json:"instructions,omitempty"`
	LanguagePreference string     `json:"language_preference,omitempty"`
	MaxOutputTokens   int         `json:"max_output_tokens,omitempty"`
	MaxSteps          int         `json:"max_steps,omitempty"`
	Input             []InputItem `json:"input"`
	Tools             []ToolDef   `json:"tools,omitempty"`
}

// responsesCost holds the cost breakdown from the API response.
type responsesCost struct {
	Currency     string  `json:"currency"`
	InputCost    float64 `json:"input_cost"`
	OutputCost   float64 `json:"output_cost"`
	TotalCost    float64 `json:"total_cost"`
}

// responsesUsage holds token usage information from the API response.
type responsesUsage struct {
	InputTokens  int64         `json:"input_tokens"`
	OutputTokens int64         `json:"output_tokens"`
	TotalTokens  int64         `json:"total_tokens"`
	Cost         responsesCost `json:"cost"`
}

// errorInfo holds error details from the API response.
type errorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

type responsesResponse struct {
	ID     string               `json:"id"`
	Model  string               `json:"model"`
	Output []responsesOutputItem `json:"output"`
	Status string               `json:"status"`
	Usage  *responsesUsage      `json:"usage,omitempty"`
	Error  *errorInfo           `json:"error,omitempty"`
}

type responsesOutputItem struct {
	Type string `json:"type"` // "message" or "function_call"

	// "message" fields
	ID      string         `json:"id,omitempty"`
	Role    string         `json:"role,omitempty"`
	Content []contentBlock `json:"content,omitempty"`

	// "function_call" fields
	CallID    string `json:"call_id,omitempty"`
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments,omitempty"`
}

type contentBlock struct {
	Type string `json:"type"` // "output_text"
	Text string `json:"text"`
}

// Chat sends input to the Perplexity Responses API.
func (c *PerplexityClient) Chat(ctx context.Context, input []InputItem) (*ChatResponse, error) {
	return c.doChat(ctx, c.model, input, nil)
}

// ChatWithModel is like Chat but allows overriding the model for a single call.
func (c *PerplexityClient) ChatWithModel(ctx context.Context, model string, input []InputItem) (*ChatResponse, error) {
	return c.doChat(ctx, model, input, nil)
}

// ChatWithTools sends input along with tool definitions the model may invoke.
func (c *PerplexityClient) ChatWithTools(ctx context.Context, input []InputItem, tools []ToolDef) (*ChatResponse, error) {
	return c.doChat(ctx, c.model, input, tools)
}

// doChat is the shared implementation for all chat methods.
//
// On error the returned ChatResponse may still be non-nil and carry the raw
// request/response bodies so callers (e.g. LoggingClient) can always log them.
func (c *PerplexityClient) doChat(ctx context.Context, model string, input []InputItem, tools []ToolDef) (*ChatResponse, error) {
	reqBody := responsesRequest{
		Model:              model,
		Instructions:       c.instructions,
		LanguagePreference: defaultLanguagePreference,
		MaxOutputTokens:    defaultMaxOutputTokens,
		MaxSteps:           defaultMaxSteps,
		Input:              input,
		Tools:              tools,
	}

	rawRequest, err := json.MarshalIndent(reqBody, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	// Build a partial ChatResponse immediately so the raw request body is
	// available for logging even if subsequent steps fail.
	chatResp := &ChatResponse{
		RawRequestBody: rawRequest,
	}

	url := fmt.Sprintf("%s/v1/responses", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(rawRequest))
	if err != nil {
		return chatResp, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return chatResp, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	rawResponse, err := io.ReadAll(resp.Body)
	if err != nil {
		return chatResp, fmt.Errorf("read response body: %w", err)
	}

	chatResp.RawResponseBody = rawResponse

	if resp.StatusCode != http.StatusOK {
		return chatResp, fmt.Errorf("perplexity API error (status %d): %s", resp.StatusCode, string(rawResponse))
	}

	var pResp responsesResponse
	if err := json.Unmarshal(rawResponse, &pResp); err != nil {
		return chatResp, fmt.Errorf("unmarshal response: %w", err)
	}

	chatResp.Model = pResp.Model

	// Capture usage information if available.
	if pResp.Usage != nil {
		chatResp.Usage = &Usage{
			InputTokens:  pResp.Usage.InputTokens,
			OutputTokens: pResp.Usage.OutputTokens,
			TotalTokens:  pResp.Usage.TotalTokens,
			InputCost:    pResp.Usage.Cost.InputCost,
			OutputCost:   pResp.Usage.Cost.OutputCost,
			TotalCost:    pResp.Usage.Cost.TotalCost,
			Currency:     pResp.Usage.Cost.Currency,
		}
	}

	// Capture error information if present.
	if pResp.Error != nil {
		chatResp.Error = &ErrorInfo{
			Code:    pResp.Error.Code,
			Message: pResp.Error.Message,
			Type:    pResp.Error.Type,
		}
	}

	// Walk the output array and collect text content + function calls.
	for _, item := range pResp.Output {
		switch item.Type {
		case "message":
			for _, block := range item.Content {
				if block.Type == "output_text" {
					chatResp.Content += block.Text
				}
			}
		case "function_call":
			chatResp.FunctionCalls = append(chatResp.FunctionCalls, FunctionCall{
				ID:        item.ID,
				CallID:    item.CallID,
				Name:      item.Name,
				Arguments: item.Arguments,
			})
		}
	}

	return chatResp, nil
}

// Provider returns "perplexity".
func (c *PerplexityClient) Provider() string {
	return "perplexity"
}
