package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func producerBase() string {
	if v := os.Getenv("COFFEE_PRODUCER_URL"); v != "" {
		return v
	}
	return "http://localhost:3000"
}

func redisBase() string {
	if v := os.Getenv("COFFEE_REDIS_URL"); v != "" {
		return v
	}
	return "http://localhost:3001"
}

type PlaceOrderInput struct {
	CustomerName string `json:"customer_name" jsonschema:"Customer name (letters, digits, and hyphens only)"`
	CoffeeType   string `json:"coffee_type"   jsonschema:"Type of coffee to order (e.g. espresso, latte)"`
}

type ListOrderKeysInput struct{}

type GetOrderInput struct {
	Key string `json:"key" jsonschema:"Customer name used when placing the order"`
}

func coffeeGet(url string) (string, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)

	log.Printf("[coffee] GET %s", url)
	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	log.Printf("[coffee] GET %s → %d (%s)", url, resp.StatusCode, time.Since(start))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}
	return string(body), nil
}

func coffeePost(url string, payload any) (string, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)

	log.Printf("[coffee] POST %s body=%s", url, string(data))
	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	log.Printf("[coffee] POST %s → %d (%s)", url, resp.StatusCode, time.Since(start))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}
	return string(body), nil
}

func HandlePlaceOrder(_ context.Context, _ *mcp.CallToolRequest, in PlaceOrderInput) (*mcp.CallToolResult, any, error) {
	result, err := coffeePost(producerBase()+"/order", map[string]string{
		"customer_name": in.CustomerName,
		"coffee_type":   in.CoffeeType,
	})
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: result}},
	}, nil, nil
}

func HandleListOrderKeys(_ context.Context, _ *mcp.CallToolRequest, _ ListOrderKeysInput) (*mcp.CallToolResult, any, error) {
	result, err := coffeeGet(redisBase() + "/order/keys")
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: result}},
	}, nil, nil
}

func HandleGetOrder(_ context.Context, _ *mcp.CallToolRequest, in GetOrderInput) (*mcp.CallToolResult, any, error) {
	result, err := coffeeGet(fmt.Sprintf("%s/order/%s", redisBase(), in.Key))
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: result}},
	}, nil, nil
}
