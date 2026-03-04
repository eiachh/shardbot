package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/eiachh/shardbot/internal/ai"
	"github.com/eiachh/shardbot/internal/config"
	"github.com/eiachh/shardbot/internal/msglog"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	baseClient, err := ai.NewClient(cfg)
	if err != nil {
		log.Fatalf("failed to create AI client: %v", err)
	}

	logger, err := msglog.New(cfg.MsgLogDir)
	if err != nil {
		log.Fatalf("failed to create message logger: %v", err)
	}

	client := ai.NewLoggingClient(baseClient, logger)

	fmt.Printf("shardbot started (provider: %s)\n", client.Provider())

	// Quick demo: send a single user message
	ctx := context.Background()
	messages := []ai.Message{
		{Role: "user", Content: "Hello, who are you?"},
	}

	resp, err := client.Chat(ctx, messages)
	if err != nil {
		fmt.Fprintf(os.Stderr, "chat error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("response (model %s):\n%s\n", resp.Model, resp.Content)
}
