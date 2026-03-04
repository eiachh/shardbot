package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/eiachh/shardbot/internal/ai"
	"github.com/eiachh/shardbot/internal/config"
	"github.com/eiachh/shardbot/internal/msglog"
	"github.com/eiachh/shardbot/internal/tools"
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

	// Register tools.
	registry := tools.NewRegistry()
	tools.RegisterTestFunc1(registry)

	fmt.Printf("shardbot started (provider: %s)\n\n", client.Provider())

	ctx := context.Background()

	// ── Step 1: simple greeting ────────────────────────────────────────
	input := []ai.InputItem{
		ai.UserMsg("Hello who are you answer with 1 word"),
	}

	fmt.Println("=== Step 1: Sending initial message ===")
	resp, err := client.Chat(ctx, input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "chat error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Response (model %s): %s\n\n", resp.Model, resp.Content)

	// ── Step 2: ask the model to use testFunc1 (tools provided) ────────
	input = append(input, ai.AssistantMsg(resp.Content))
	input = append(input, ai.UserMsg("please use testFunc1 and write down the response from it"))

	fmt.Println("=== Step 2: Requesting tool use ===")
	resp, err = client.ChatWithTools(ctx, input, registry.ToolDefs())
	if err != nil {
		fmt.Fprintf(os.Stderr, "chat error: %v\n", err)
		os.Exit(1)
	}

	if len(resp.FunctionCalls) == 0 {
		// Model responded with text instead of a function call.
		fmt.Printf("Response (no function calls): %s\n", resp.Content)
		os.Exit(0)
	}

	fmt.Printf("Model requested %d function call(s)\n", len(resp.FunctionCalls))

	// ── Step 3: execute function calls and send results back ───────────
	for _, fc := range resp.FunctionCalls {
		fmt.Printf("  → calling %s(%s)\n", fc.Name, fc.Arguments)

		result, ok := registry.Execute(fc.Name, fc.Arguments)
		if !ok {
			result = fmt.Sprintf("error: unknown tool %q", fc.Name)
		}

		fmt.Printf("  ← result: %s\n", result)

		// Echo the function_call back and append our output.
		input = append(input, fc.InputItem())
		input = append(input, ai.FuncCallOutput(fc.CallID, result))
	}

	fmt.Println("\n=== Step 3: Sending tool results back ===")
	resp, err = client.ChatWithTools(ctx, input, registry.ToolDefs())
	if err != nil {
		fmt.Fprintf(os.Stderr, "chat error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Final response (model %s): %s\n\n", resp.Model, resp.Content)
	fmt.Println("=== Done ===")
}
