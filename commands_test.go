package main

import (
	"testing"
	"time"

	"pokedex/internal/pokecache"
)

func newTestConfig() *Config {
	return &Config{
		Cache:         pokecache.NewCache(time.Minute),
		CaughtPokemon: make(map[string]Pokemon),
		LocationURLs:  make(map[string]string),
	}
}

func TestCommandExit(t *testing.T) {
	cfg := newTestConfig()

	err := commandExit(cfg, nil)

	if err != nil {
		t.Fatal(err)
	}

	if !cfg.ShouldExit {
		t.Error("Expected ShouldExit to be true")
	}
}

func TestCatchSuccess(t *testing.T) {
	cfg := newTestConfig()

	pokemon := Pokemon{
		Name: "pikachu",
	}

	caught := tryCatch(cfg, pokemon, 49)

	if !caught {
		t.Fatal("Expected successful catch")
	}

	if _, exists := cfg.CaughtPokemon["pikachu"]; !exists {
		t.Error("Expected Pokemon to be saved")
	}
}

func TestCatchFailure(t *testing.T) {
	cfg := newTestConfig()

	pokemon := Pokemon{
		Name: "pikachu",
	}

	caught := tryCatch(cfg, pokemon, 50)

	if caught {
		t.Error("Expected catch to fail")
	}

	if _, exists := cfg.CaughtPokemon["pikachu"]; exists {
		t.Error("Pokemon should not be saved")
	}
}

func TestInspectCaughtPokemon(t *testing.T) {
	cfg := newTestConfig()

	cfg.CaughtPokemon["pikachu"] = Pokemon{
		Name:   "pikachu",
		Height: 4,
		Weight: 60,
	}

	err := commandInspect(cfg, []string{"pikachu"})

	if err != nil {
		t.Fatal(err)
	}
}

func TestInspectMissingPokemon(t *testing.T) {
	cfg := newTestConfig()

	err := commandInspect(cfg, []string{"pikachu"})

	if err == nil {
		t.Error("Expected error for uncaught Pokemon")
	}
}

func TestPokedexEmpty(t *testing.T) {
	cfg := newTestConfig()

	err := commandPokedex(cfg, nil)

	if err != nil {
		t.Fatal(err)
	}
}

func TestMapBackWithoutPreviousPage(t *testing.T) {
	cfg := newTestConfig()

	err := commandMapBack(cfg, nil)

	if err == nil {
		t.Error("Expected no previous page error")
	}
}

func TestMapWithoutNextPage(t *testing.T) {
	cfg := newTestConfig()

	err := commandMap(cfg, nil)

	if err == nil {
		t.Error("Expected no next page error")
	}
}

func TestExploreUnknownArea(t *testing.T) {
	cfg := newTestConfig()

	err := commandExplore(cfg, []string{"unknown-area"})

	if err == nil {
		t.Error("Expected unknown area error")
	}
}

func TestInvalidArguments(t *testing.T) {
	cases := []struct {
		name     string
		callback func(*Config, []string) error
		args     []string
	}{
		{"catch", commandCatch, nil},
		{"explore", commandExplore, nil},
		{"inspect", commandInspect, nil},
		{"pokedex", commandPokedex, []string{"extra"}},
		{"exit", commandExit, []string{"extra"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := newTestConfig()

			err := tc.callback(cfg, tc.args)

			if err == nil {
				t.Error("Expected invalid arguments error")
			}
		})
	}
}
