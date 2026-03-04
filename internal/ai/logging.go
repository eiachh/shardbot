package ai

import (
	"context"
	"log"

	"github.com/eiachh/shardbot/internal/msglog"
)

// LoggingClient is a decorator around any Client that persists every
// sent and received message to individual files via msglog.Logger.
type LoggingClient struct {
	inner  Client
	logger *msglog.Logger
}

// NewLoggingClient wraps an existing Client with message-level file logging.
func NewLoggingClient(inner Client, logger *msglog.Logger) *LoggingClient {
	return &LoggingClient{inner: inner, logger: logger}
}

// Chat logs each outbound message, delegates to the inner client, then logs the response.
func (lc *LoggingClient) Chat(ctx context.Context, messages []Message) (*ChatResponse, error) {
	lc.logSentMessages(messages)

	resp, err := lc.inner.Chat(ctx, messages)
	if err != nil {
		return nil, err
	}

	lc.logReceivedResponse(resp)
	return resp, nil
}

// ChatWithModel logs each outbound message, delegates to the inner client, then logs the response.
func (lc *LoggingClient) ChatWithModel(ctx context.Context, model string, messages []Message) (*ChatResponse, error) {
	lc.logSentMessages(messages)

	resp, err := lc.inner.ChatWithModel(ctx, model, messages)
	if err != nil {
		return nil, err
	}

	lc.logReceivedResponse(resp)
	return resp, nil
}

// Provider delegates to the inner client.
func (lc *LoggingClient) Provider() string {
	return lc.inner.Provider()
}

func (lc *LoggingClient) logSentMessages(messages []Message) {
	for _, m := range messages {
		if err := lc.logger.LogSent(m.Role, m.Content); err != nil {
			log.Printf("msglog: failed to log sent message: %v", err)
		}
	}
}

func (lc *LoggingClient) logReceivedResponse(resp *ChatResponse) {
	if err := lc.logger.LogReceived("assistant", resp.Content); err != nil {
		log.Printf("msglog: failed to log received message: %v", err)
	}
}
