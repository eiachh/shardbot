package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// PerplexityClient is the real implementation of Client backed by the Perplexity API.
type PerplexityClient struct {
	apiKey  string
	baseURL string
	model   string
	http    *http.Client
}

// NewPerplexityClient creates a new PerplexityClient.
func NewPerplexityClient(apiKey, baseURL, model string) *PerplexityClient {
	return &PerplexityClient{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
		http:    &http.Client{},
	}
}

// --- Perplexity API request / response structures ---

type perplexityRequest struct {
	Model    string              `json:"model"`
	Messages []perplexityMessage `json:"messages"`
}

type perplexityMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type perplexityResponse struct {
	ID      string              `json:"id"`
	Model   string              `json:"model"`
	Choices []perplexityChoice  `json:"choices"`
}

type perplexityChoice struct {
	Message perplexityMessage `json:"message"`
}

// Chat sends the conversation to the Perplexity API and returns the response.
func (c *PerplexityClient) Chat(ctx context.Context, messages []Message) (*ChatResponse, error) {
	return c.ChatWithModel(ctx, c.model, messages)
}

// ChatWithModel sends the conversation using the specified model override.
func (c *PerplexityClient) ChatWithModel(ctx context.Context, model string, messages []Message) (*ChatResponse, error) {
	pMsgs := make([]perplexityMessage, len(messages))
	for i, m := range messages {
		pMsgs[i] = perplexityMessage{Role: m.Role, Content: m.Content}
	}

	reqBody := perplexityRequest{
		Model:    model,
		Messages: pMsgs,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/chat/completions", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("perplexity API error (status %d): %s", resp.StatusCode, string(respBytes))
	}

	var pResp perplexityResponse
	if err := json.Unmarshal(respBytes, &pResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if len(pResp.Choices) == 0 {
		return nil, fmt.Errorf("perplexity API returned no choices")
	}

	return &ChatResponse{
		Content: pResp.Choices[0].Message.Content,
		Model:   pResp.Model,
	}, nil
}

// Provider returns "perplexity".
func (c *PerplexityClient) Provider() string {
	return "perplexity"
}
