package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/joho/godotenv"
)

const (
	anthropicModel = anthropic.ModelClaudeSonnet4_6
	maxTokens      = 1024
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: weather-client <path-to-server-binary>")
		os.Exit(1)
	}

	// Try .env in cwd first, then next to the binary.
	if err := godotenv.Load(); err != nil {
		if exe, err2 := os.Executable(); err2 == nil {
			_ = godotenv.Load(filepath.Join(filepath.Dir(exe), ".env"))
		}
	}

	ctx := context.Background()

	mc, err := newMCPClient(ctx, os.Args[1])
	if err != nil {
		log.Fatalf("failed to connect to MCP server: %v", err)
	}
	defer mc.close()

	tools, err := mc.listTools(ctx)
	if err != nil {
		log.Fatalf("failed to list tools: %v", err)
	}
	var toolNames []string
	for _, t := range tools {
		toolNames = append(toolNames, t.Name)
	}
	fmt.Println("\nConnected to server with tools:", toolNames)

	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "\nNo ANTHROPIC_API_KEY found. Set it in weather-client/.env or export it.")
		return
	}

	anthropicClient := anthropic.NewClient()
	anthropicTools := mc.toAnthropicTools(tools)

	fmt.Println("\nMCP Client Started!")
	fmt.Println("Type your queries or 'quit' to exit.")

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\nQuery: ")
		if !scanner.Scan() {
			break
		}
		query := strings.TrimSpace(scanner.Text())
		if query == "" {
			continue
		}
		if strings.ToLower(query) == "quit" {
			break
		}

		response, err := processQuery(ctx, anthropicClient, mc, anthropicTools, query)
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nError: %v\n", err)
			continue
		}
		fmt.Println("\n" + response)
	}
}

func processQuery(ctx context.Context, client anthropic.Client, mc *mcpClient, tools []anthropic.ToolUnionParam, query string) (string, error) {
	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock(query)),
	}

	var finalText []string

	for {
		log.Printf("[claude] sending request (model=%s, messages=%d)", anthropicModel, len(messages))
		start := time.Now()
		resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
			Model:     anthropicModel,
			MaxTokens: maxTokens,
			Messages:  messages,
			Tools:     tools,
		})
		if err != nil {
			log.Printf("[claude] request failed after %s: %v", time.Since(start), err)
			return "", fmt.Errorf("claude API: %w", err)
		}
		log.Printf("[claude] response received in %s (stop_reason=%s)", time.Since(start), resp.StopReason)

		var assistantBlocks []anthropic.ContentBlockParamUnion
		var toolCalls []anthropic.ContentBlockUnion

		for _, block := range resp.Content {
			switch block.Type {
			case "text":
				finalText = append(finalText, block.Text)
				assistantBlocks = append(assistantBlocks, anthropic.NewTextBlock(block.Text))
			case "tool_use":
				toolCalls = append(toolCalls, block)
				assistantBlocks = append(assistantBlocks, anthropic.NewToolUseBlock(block.ID, block.Input, block.Name))
			}
		}

		if len(toolCalls) == 0 {
			break
		}

		messages = append(messages, anthropic.NewAssistantMessage(assistantBlocks...))

		var toolResultBlocks []anthropic.ContentBlockParamUnion
		for _, toolCall := range toolCalls {
			finalText = append(finalText, fmt.Sprintf("[Calling tool %s]", toolCall.Name))

			var args map[string]any
			if err := json.Unmarshal(toolCall.Input, &args); err != nil {
				return "", fmt.Errorf("unmarshal tool input: %w", err)
			}

			result, err := mc.callTool(ctx, toolCall.Name, args)
			if err != nil {
				result = fmt.Sprintf("Error calling tool: %v", err)
			}

			toolResultBlocks = append(toolResultBlocks, anthropic.NewToolResultBlock(toolCall.ID, result, false))
		}

		messages = append(messages, anthropic.NewUserMessage(toolResultBlocks...))
	}

	return strings.Join(finalText, "\n"), nil
}
