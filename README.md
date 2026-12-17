# Pokedex CLI

An interactive command-line application written in Go that retrieves data from the PokéAPI, explores locations, and manages an in-memory Pokémon collection.

## Features

- Interactive REPL and command registry
- REST API integration and JSON deserialization
- Forward and backward pagination
- In-memory caching with TTL expiration
- Thread-safe cache protected by mutexes
- Background cache cleanup using goroutines
- Graceful shutdown using context and WaitGroup
- Pokémon collection management
- Unit and HTTP integration tests

## Tech Stack

- Go
- REST API
- JSON
- Go standard library
- Go testing framework
- PokéAPI

## Getting Started

Clone the repository:

```bash
git clone https://github.com/Mhmdhalim/pokedex.git
cd pokedex
```

Make sure your installed Go version meets the requirement in `go.mod`.

Run the application:

```bash
go run .
```

Alternatively, build an executable:

```bash
go build -o pokedex .
./pokedex
```

## Available Commands

| Command | Description |
|---|---|
| `help` | Display available commands |
| `map` | Display the next page of locations |
| `mapb` | Display the previous page |
| `explore <area-name>` | Explore a previously listed location |
| `catch <pokemon-name>` | Attempt to catch a Pokémon |
| `inspect <pokemon-name>` | Inspect a caught Pokémon |
| `pokedex` | Display all caught Pokémon |
| `exit` | Exit the application |

## Architecture

```text
pokedex/
├── main.go
├── repl.go
├── commands.go
├── api.go
├── models.go
├── config.go
├── api_test.go
├── commands_test.go
├── repl_test.go
└── internal/
    └── pokecache/
        ├── cache.go
        └── cache_test.go
```

The application separates command handling, API communication, data models, application state, and caching.

The cache uses a mutex to synchronize access and a background goroutine to remove expired entries.

## Testing

Run all tests:

```bash
go test ./... -v
```

Run the race detector:

```bash
CGO_ENABLED=1 go test -race ./...
```

Check test coverage:

```bash
go test ./... -cover
```

## Engineering Concepts

- Separation of concerns
- Dependency injection
- Explicit error handling
- Pointer receivers
- Concurrency and synchronization
- Cache invalidation
- Context cancellation
- Automated testing

## Limitations

- Collection data is stored in memory and is lost when the application exits.
- Catch attempts use a simplified 50% success probability.
- Exploring a location by name requires listing it first.
- API requests depend on the availability of PokéAPI.

## Author

Mohamed Moussa

[GitHub](https://github.com/Mhmdhalim)

## Acknowledgments

This is an educational project using the public PokéAPI. It is not affiliated with Nintendo or The Pokémon Company.