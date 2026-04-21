package main

import (
	"log"
	"net/http"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8083"
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "gatto-generic-cat", Version: "v1.0.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_alerts",
		Description: "Get weather alerts for a US state.",
	}, handleGetAlerts)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_forecast",
		Description: "Get weather forecast for a location.",
	}, handleGetForecast)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_pokemon",
		Description: "Get information about a Pokemon by name or ID.",
	}, handleGetPokemon)

	// TODO: implement StreamableClientTransport and use that instead of SSEHandler to support streaming responses.
	handler := mcp.NewSSEHandler(func(*http.Request) *mcp.Server { return server }, nil)
	log.Printf("weather MCP server listening on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
