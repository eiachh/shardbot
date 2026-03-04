package ai

import (
	"context"
	"log"

	"github.com/eiachh/shardbot/internal/msglog"
)

// LoggingClient is a decorator around any Client that persists the full
// JSON request and response bodies to individual files via msglog.Logger.
type LoggingClient struct {
	inner  Client
	logger *msglog.Logger
}

// NewLoggingClient wraps an existing Client with full JSON body logging.
func NewLoggingClient(inner Client, logger *msglog.Logger) *LoggingClient {
	return &LoggingClient{inner: inner, logger: logger}
}

// Chat delegates to the inner client and logs the raw JSON request/response.
// Logging happens regardless of whether the inner call returns an error,
// ensuring every outbound request and inbound response is persisted.
func (lc *LoggingClient) Chat(ctx context.Context, input []InputItem) (*ChatResponse, error) {
	resp, err := lc.inner.Chat(ctx, input)
	lc.logRaw(resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// ChatWithModel delegates to the inner client and logs the raw JSON request/response.
// Logging happens regardless of whether the inner call returns an error.
func (lc *LoggingClient) ChatWithModel(ctx context.Context, model string, input []InputItem) (*ChatResponse, error) {
	resp, err := lc.inner.ChatWithModel(ctx, model, input)
	lc.logRaw(resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// ChatWithTools delegates to the inner client and logs the raw JSON request/response.
// Logging happens regardless of whether the inner call returns an error.
func (lc *LoggingClient) ChatWithTools(ctx context.Context, input []InputItem, tools []ToolDef) (*ChatResponse, error) {
	resp, err := lc.inner.ChatWithTools(ctx, input, tools)
	lc.logRaw(resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// Provider delegates to the inner client.
func (lc *LoggingClient) Provider() string {
	return lc.inner.Provider()
}

func (lc *LoggingClient) logRaw(resp *ChatResponse) {
	if resp == nil {
		return
	}
	if len(resp.RawRequestBody) > 0 {
		if err := lc.logger.LogSent(resp.RawRequestBody); err != nil {
			log.Printf("msglog: failed to log sent body: %v", err)
		}
	}
	if len(resp.RawResponseBody) > 0 {
		if err := lc.logger.LogReceived(resp.RawResponseBody); err != nil {
			log.Printf("msglog: failed to log received body: %v", err)
		}
	}
}
