package ai

import "context"

// MockClient is a no-op implementation of Client used for testing and development.
type MockClient struct{}

// NewMockClient creates a new MockClient.
func NewMockClient() *MockClient {
	return &MockClient{}
}

// Chat is a stub that returns an empty response.
func (m *MockClient) Chat(ctx context.Context, messages []Message) (*ChatResponse, error) {
	return &ChatResponse{}, nil
}

// ChatWithModel is a stub that returns an empty response.
func (m *MockClient) ChatWithModel(ctx context.Context, model string, messages []Message) (*ChatResponse, error) {
	return &ChatResponse{}, nil
}

// Provider returns "mock".
func (m *MockClient) Provider() string {
	return "mock"
}
