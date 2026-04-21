# Go MCP Weather & Pokémon Client

A Go port of the Python MCP weather app. The server exposes three tools over the MCP stdio transport; the client spawns the server and uses Claude to answer natural-language queries.

## Tools

| Tool | Description |
|------|-------------|
| `get_alerts` | Active weather alerts for a US state (e.g. `CA`, `NY`) |
| `get_forecast` | 5-period weather forecast for a latitude/longitude |
| `get_pokemon` | Pokédex info for a Pokémon name or numeric ID |

## Prerequisites

- Go 1.26+
- An Anthropic API key

## Setup

1. **Clone / enter the directory**

   ```bash
   cd go-mcp-sonnet
   ```

2. **Add your API key**

   ```bash
   echo "ANTHROPIC_API_KEY=your-key-here" > weather-client/.env
   ```

## Build

```bash
# Build the server binary
go build -o weather-server/weather-server ./weather-server

# Build the client binary
go build -o weather-client/weather-client ./weather-client
```

## Run

```bash
./weather-client/weather-client ./weather-server/weather-server
```

The client prints the available tools, then drops into a REPL:

```
Connected to server with tools: [get_alerts get_forecast get_pokemon]

MCP Client Started!
Type your queries or 'quit' to exit.

Query: weather alerts in TX
Query: forecast for 40.71,-74.00
Query: tell me about charizard
Query: quit
```

Type `quit` to exit.

## During development (no pre-built binary)

You can run both components with `go run` directly:

```bash
# Terminal 1 — or just let the client spawn it:
go run ./weather-server

# The client can also spawn it inline:
go run ./weather-client "go run ../weather-server"
```

> **Note:** passing `go run ...` as the server path only works if the binary arg is a single string that your shell splits. For normal use, build both binaries first.

## Project layout

```
go-mcp-sonnet/
├── go.work
├── README.md
├── weather-server/
│   ├── go.mod
│   ├── main.go        # server bootstrap, tool registration
│   ├── nws.go         # NWS API client (get_alerts, get_forecast)
│   └── pokeapi.go     # PokéAPI client (get_pokemon)
└── weather-client/
    ├── go.mod
    ├── main.go        # REPL entrypoint, Claude multi-turn loop
    ├── mcpclient.go   # MCP session wrapper, tool→Anthropic conversion
    └── .env           # ANTHROPIC_API_KEY (gitignore this)
```
