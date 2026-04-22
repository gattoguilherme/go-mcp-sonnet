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

func pokeBase() string {
	if v := os.Getenv("POKE_API_BASE"); v != "" {
		return v
	}
	return "https://pokeapi.co/api/v2"
}

type PokemonInput struct {
	NameOrID string `json:"name_or_id" jsonschema:"Pokemon name (e.g. pikachu) or numeric ID (e.g. 25)"`
}

func pokeGet(url string) (map[string]any, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")

	log.Printf("[PokeAPI] GET %s", url)
	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("[PokeAPI] GET %s failed after %s: %v", url, time.Since(start), err)
		return nil, err
	}
	defer resp.Body.Close()
	log.Printf("[PokeAPI] GET %s -> %d (%s)", url, resp.StatusCode, time.Since(start))
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("PokeAPI returned %d", resp.StatusCode)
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

func formatPokemon(data map[string]any) string {
	name, _ := data["name"].(string)
	id := data["id"]
	height, _ := data["height"].(float64)
	weight, _ := data["weight"].(float64)
	baseExp := data["base_experience"]

	var typeNames []string
	if types, ok := data["types"].([]any); ok {
		for _, t := range types {
			if tm, ok := t.(map[string]any); ok {
				if typ, ok := tm["type"].(map[string]any); ok {
					if n, ok := typ["name"].(string); ok {
						typeNames = append(typeNames, n)
					}
				}
			}
		}
	}

	var abilityNames []string
	if abilities, ok := data["abilities"].([]any); ok {
		for _, a := range abilities {
			if am, ok := a.(map[string]any); ok {
				if ability, ok := am["ability"].(map[string]any); ok {
					n, _ := ability["name"].(string)
					hidden, _ := am["is_hidden"].(bool)
					if hidden {
						n += " (hidden)"
					}
					abilityNames = append(abilityNames, n)
				}
			}
		}
	}

	var statLines []string
	if stats, ok := data["stats"].([]any); ok {
		for _, s := range stats {
			if sm, ok := s.(map[string]any); ok {
				stat, _ := sm["stat"].(map[string]any)
				statName, _ := stat["name"].(string)
				baseStat := sm["base_stat"]
				statLines = append(statLines, fmt.Sprintf("  - %s: %v", statName, baseStat))
			}
		}
	}

	typesStr := strings.Join(typeNames, ", ")
	if typesStr == "" {
		typesStr = "Unknown"
	}
	abilitiesStr := strings.Join(abilityNames, ", ")
	if abilitiesStr == "" {
		abilitiesStr = "Unknown"
	}
	statsStr := strings.Join(statLines, "\n")
	if statsStr == "" {
		statsStr = "  (none)"
	}

	title := strings.Title(name)
	return fmt.Sprintf(`
Name: %s
ID: %v
Height: %g m
Weight: %g kg
Base Experience: %v
Types: %s
Abilities: %s
Stats:
%s
`, title, id, height/10, weight/10, baseExp, typesStr, abilitiesStr, statsStr)
}

func HandleGetPokemon(ctx context.Context, req *mcp.CallToolRequest, in PokemonInput) (*mcp.CallToolResult, any, error) {
	log.Printf("[tool] get_pokemon name_or_id=%s", in.NameOrID)
	url := fmt.Sprintf("%s/pokemon/%s/", pokeBase(), strings.ToLower(strings.TrimSpace(in.NameOrID)))
	data, err := pokeGet(url)
	if err != nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{
				Text: fmt.Sprintf("Unable to fetch Pokemon '%s'. Check the name or ID and try again.", in.NameOrID),
			}},
		}, nil, nil
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: formatPokemon(data)}},
	}, nil, nil
}
