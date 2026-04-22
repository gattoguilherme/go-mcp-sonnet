package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const userAgent = "weather-app/1.0"

func nwsBase() string {
	if v := os.Getenv("NWS_API_BASE"); v != "" {
		return v
	}
	return "https://api.weather.gov"
}

type AlertsInput struct {
	State string `json:"state" jsonschema:"Two-letter US state code (e.g. CA, NY)"`
}

type ForecastInput struct {
	Latitude  float64 `json:"latitude"  jsonschema:"Latitude of the location"`
	Longitude float64 `json:"longitude" jsonschema:"Longitude of the location"`
}

func nwsGet(url string) (map[string]any, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/geo+json")

	log.Printf("[NWS] GET %s", url)
	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("[NWS] GET %s failed after %s: %v", url, time.Since(start), err)
		return nil, err
	}
	defer resp.Body.Close()
	log.Printf("[NWS] GET %s -> %d (%s)", url, resp.StatusCode, time.Since(start))
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("NWS API returned %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}
	return data, nil
}

func formatAlert(feature map[string]any) string {
	props, _ := feature["properties"].(map[string]any)
	get := func(k string) string {
		v, _ := props[k].(string)
		if v == "" {
			return "Unknown"
		}
		return v
	}
	instruction := props["instruction"]
	instrStr := "No specific instructions provided"
	if s, ok := instruction.(string); ok && s != "" {
		instrStr = s
	}
	return fmt.Sprintf(`
Event: %s
Area: %s
Severity: %s
Description: %s
Instructions: %s
`, get("event"), get("areaDesc"), get("severity"), get("description"), instrStr)
}

func HandleGetAlerts(ctx context.Context, req *mcp.CallToolRequest, in AlertsInput) (*mcp.CallToolResult, any, error) {
	log.Printf("[tool] get_alerts state=%s", in.State)
	url := fmt.Sprintf("%s/alerts/active/area/%s", nwsBase(), in.State)
	data, err := nwsGet(url)
	if err != nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: "Unable to fetch alerts or no alerts found."}},
		}, nil, nil
	}

	featuresRaw, ok := data["features"]
	if !ok {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: "Unable to fetch alerts or no alerts found."}},
		}, nil, nil
	}

	features, _ := featuresRaw.([]any)
	if len(features) == 0 {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: "No active alerts for this state."}},
		}, nil, nil
	}

	var parts []string
	for _, f := range features {
		if feature, ok := f.(map[string]any); ok {
			parts = append(parts, formatAlert(feature))
		}
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: strings.Join(parts, "\n---\n")}},
	}, nil, nil
}

func formatForecast(period map[string]any) string {
	name, _ := period["name"].(string)
	temp := period["temperature"]
	tempUnit, _ := period["temperatureUnit"].(string)
	wind, _ := period["windSpeed"].(string)
	windDir, _ := period["windDirection"].(string)
	detail, _ := period["detailedForecast"].(string)
	return fmt.Sprintf(`
%s:
Temperature: %v°%s
Wind: %s %s
Forecast: %s
`, name, temp, tempUnit, wind, windDir, detail)
}

func HandleGetForecast(ctx context.Context, req *mcp.CallToolRequest, in ForecastInput) (*mcp.CallToolResult, any, error) {
	log.Printf("[tool] get_forecast lat=%g lon=%g", in.Latitude, in.Longitude)
	pointsURL := fmt.Sprintf("%s/points/%g,%g", nwsBase(), in.Latitude, in.Longitude)
	pointsData, err := nwsGet(pointsURL)
	if err != nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: "Unable to fetch forecast data for this location."}},
		}, nil, nil
	}

	props, _ := pointsData["properties"].(map[string]any)
	forecastURL, _ := props["forecast"].(string)
	if forecastURL == "" {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: "Unable to fetch forecast data for this location."}},
		}, nil, nil
	}

	forecastData, err := nwsGet(forecastURL)
	if err != nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: "Unable to fetch detailed forecast."}},
		}, nil, nil
	}

	fProps, _ := forecastData["properties"].(map[string]any)
	periodsRaw, _ := fProps["periods"].([]any)

	var parts []string
	for i, p := range periodsRaw {
		if i >= 5 {
			break
		}
		if period, ok := p.(map[string]any); ok {
			parts = append(parts, formatForecast(period))
		}
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: strings.Join(parts, "\n---\n")}},
	}, nil, nil
}
