package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	anthropic "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/packages/param"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type mcpClient struct {
	session *mcp.ClientSession
}

func newMCPClient(ctx context.Context, serverURL string) (*mcpClient, error) {
	// TODO: implementStreamableClientTransport to support streaming responses.
	transport := &mcp.SSEClientTransport{Endpoint: serverURL}

	client := mcp.NewClient(&mcp.Implementation{Name: "weather-client", Version: "v1.0.0"}, nil)
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	return &mcpClient{session: session}, nil
}

func (c *mcpClient) close() {
	c.session.Close()
}

func (c *mcpClient) listTools(ctx context.Context) ([]*mcp.Tool, error) {
	res, err := c.session.ListTools(ctx, nil)
	if err != nil {
		return nil, err
	}
	return res.Tools, nil
}

func (c *mcpClient) toAnthropicTools(tools []*mcp.Tool) []anthropic.ToolUnionParam {
	var out []anthropic.ToolUnionParam
	for _, t := range tools {
		schemaMap, _ := t.InputSchema.(map[string]any)

		props := schemaMap["properties"]
		var required []string
		if req, ok := schemaMap["required"].([]any); ok {
			for _, r := range req {
				if s, ok := r.(string); ok {
					required = append(required, s)
				}
			}
		}
		inputSchema := anthropic.ToolInputSchemaParam{
			Properties: props,
			Required:   required,
		}
		for k, v := range schemaMap {
			if k != "properties" && k != "required" && k != "type" {
				if inputSchema.ExtraFields == nil {
					inputSchema.ExtraFields = make(map[string]any)
				}
				inputSchema.ExtraFields[k] = v
			}
		}

		tp := anthropic.ToolParam{
			Name:        t.Name,
			InputSchema: inputSchema,
		}
		if t.Description != "" {
			tp.Description = param.NewOpt(t.Description)
		}
		out = append(out, anthropic.ToolUnionParam{OfTool: &tp})
	}
	return out
}

func (c *mcpClient) callTool(ctx context.Context, name string, args map[string]any) (string, error) {
	log.Printf("[mcp] call tool %s args=%v", name, args)
	start := time.Now()
	result, err := c.session.CallTool(ctx, &mcp.CallToolParams{
		Name:      name,
		Arguments: args,
	})
	if err != nil {
		log.Printf("[mcp] tool %s failed after %s: %v", name, time.Since(start), err)
		return "", err
	}
	log.Printf("[mcp] tool %s returned in %s", name, time.Since(start))
	var parts []string
	for _, content := range result.Content {
		if tc, ok := content.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
		}
	}
	return strings.Join(parts, "\n"), nil
}
