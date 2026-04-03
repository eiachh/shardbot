package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/eiachh/shardbot/internal/agent"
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

	// ── Tool Manager Setup ─────────────────────────────────────────────
	// The Manager handles both internal tools and modularis capabilities.
	// Capabilities are refreshed before each model call to catch runtime registrations.
	toolMgr := tools.NewManager()

	// Register internal tools
	tools.RegisterTestFunc1Manager(toolMgr)

	// Configure modularis and optionally start as agent
	var shardbotAgent *agent.ShardbotAgent
	if cfg.OrchestratorURL != "" {
		fmt.Printf("Connecting to orchestrator at %s...\n", cfg.OrchestratorURL)
		modRegistry := tools.NewModularisRegistry(cfg.OrchestratorURL)
		toolMgr.SetModularis(modRegistry)

		// Initial fetch to show what's available
		if err := toolMgr.RefreshCapabilities(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to fetch modularis capabilities: %v\n", err)
		} else {
			internal, caps := toolMgr.ListTools()
			fmt.Printf("Registered %d internal tools:\n", len(internal))
			for _, name := range internal {
				fmt.Printf("  - %s [internal]\n", name)
			}
			fmt.Printf("Registered %d modularis capabilities:\n", len(caps))
			for _, name := range caps {
				fmt.Printf("  - %s [capability]\n", name)
			}
		}
		fmt.Println()

		// ── Start as Agent ─────────────────────────────────────────────
		// Expose shardbot as a capability through the orchestrator
		shardbotAgent = agent.NewShardbotAgent(cfg.OrchestratorURL, client, toolMgr)
		agentID, err := shardbotAgent.Start()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to start shardbot agent: %v\n", err)
		} else {
			fmt.Printf("Shardbot agent started with ID: %s\n", agentID)
			fmt.Println("Shardbot is now available as 'shardbot.process_message' capability")
		}
		fmt.Println()
	}

	fmt.Printf("shardbot started (provider: %s)\n\n", client.Provider())

	// If running as agent, wait for shutdown signal
	if shardbotAgent != nil {
		fmt.Println("Running in agent mode - press Ctrl+C to stop")
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
		<-sigCh
		fmt.Println("\nShutting down...")
		return
	}

	// ── Interactive Mode ───────────────────────────────────────────────
	runInteractiveMode(client, toolMgr)
}

func runInteractiveMode(client ai.Client, toolMgr *tools.Manager) {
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

	// Get all tools - this refreshes capabilities automatically
	allTools, err := toolMgr.AllTools()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to refresh capabilities: %v\n", err)
		// Continue with existing tools
		allTools, _ = toolMgr.AllTools()
	}

	resp, err = client.ChatWithTools(ctx, input, allTools)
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

		result, ok := toolMgr.Execute(fc.Name, fc.Arguments)
		if !ok {
			result = fmt.Sprintf("error: unknown tool %q", fc.Name)
		}

		fmt.Printf("  ← result: %s\n", result)

		// Echo the function_call back and append our output.
		input = append(input, fc.InputItem())
		input = append(input, ai.FuncCallOutput(fc.CallID, result))
	}

	fmt.Println("\n=== Step 3: Sending tool results back ===")

	// Refresh capabilities again before the follow-up call
	allTools, err = toolMgr.AllTools()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to refresh capabilities: %v\n", err)
		allTools, _ = toolMgr.AllTools()
	}

	resp, err = client.ChatWithTools(ctx, input, allTools)
	if err != nil {
		fmt.Fprintf(os.Stderr, "chat error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Final response (model %s): %s\n\n", resp.Model, resp.Content)
	fmt.Println("=== Done ===")
}
