package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"weather-server/tools"
)

func main() {
	_ = godotenv.Load()

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8083"
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "gatto-generic-cat", Version: "v1.0.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_alerts",
		Description: "Get weather alerts for a US state.",
	}, tools.HandleGetAlerts)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_forecast",
		Description: "Get weather forecast for a location.",
	}, tools.HandleGetForecast)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_pokemon",
		Description: "Get information about a Pokemon by name or ID.",
	}, tools.HandleGetPokemon)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "place_order",
		Description: "Place a new coffee order (publishes to Kafka via go-producer).",
	}, tools.HandlePlaceOrder)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_order_keys",
		Description: "List all customer keys stored in Redis.",
	}, tools.HandleListOrderKeys)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_order",
		Description: "Get the coffee order stored for a given customer key.",
	}, tools.HandleGetOrder)

	// TODO: implement StreamableClientTransport and use that instead of SSEHandler to support streaming responses.
	sseHandler := mcp.NewSSEHandler(func(*http.Request) *mcp.Server { return server }, nil)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Accel-Buffering", "no")
		sseHandler.ServeHTTP(w, r)
	})
	log.Printf("weather MCP server listening on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
