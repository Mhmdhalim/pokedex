package main

import (
	"fmt"
	"math/rand"
	"sort"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*Config, []string) error
}

func commandExit(cfg *Config, args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("usage: exit")
	}

	fmt.Println("Closing Pokedex...")

	cfg.ShouldExit = true

	return nil
}

func commandHelp(cfg *Config, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Available commands:")

	commands := getCommands()

	for _, command := range commands {
		fmt.Printf(
			"%s: %s\n",
			command.name,
			command.description,
		)
	}

	return nil
}

func showLocations(cfg *Config, url string) error {
	data, err := getLocations(url, cfg.Cache)

	if err != nil {
		return err
	}

	for _, location := range data.Results {
		fmt.Println(location.Name)
		cfg.LocationURLs[location.Name] = location.URL
	}

	cfg.NextURL = data.Next
	cfg.PreviousURL = data.Previous

	return nil
}

func commandMap(cfg *Config, args []string) error {
	if cfg.NextURL == nil {
		return fmt.Errorf("no more locations")
	}

	return showLocations(cfg, *cfg.NextURL)
}

func commandMapBack(cfg *Config, args []string) error {
	if cfg.PreviousURL == nil {
		return fmt.Errorf("no previous page")
	}

	return showLocations(cfg, *cfg.PreviousURL)
}
func commandExplore(cfg *Config, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: explore <area-name>")
	}

	areaName := args[0]

	url, exists := cfg.LocationURLs[areaName]

	if !exists {
		return fmt.Errorf("unknown area: %s. Use map first", areaName)
	}

	fmt.Printf("Exploring %s...\n", areaName)

	data, err := getLocationArea(url, cfg.Cache)

	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")

	for _, encounter := range data.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}

	return nil
}
func commandCatch(cfg *Config, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: catch <pokemon-name>")
	}

	url := fmt.Sprintf(
		"https://pokeapi.co/api/v2/pokemon/%s/",
		args[0],
	)

	data, err := getPokemon(url, cfg.Cache)

	if err != nil {
		return err
	}

	_, exists := cfg.CaughtPokemon[data.Name]

	if exists {
		fmt.Printf("You already caught %s\n", data.Name)
		return nil
	}

	fmt.Printf("Attempting to catch %s...\n", data.Name)

	if tryCatch(cfg, data, rand.Intn(100)) {
		fmt.Printf("%s was caught!\n", data.Name)
	} else {
		fmt.Printf("%s escaped!\n", data.Name)
	}

	return nil
}

func commandInspect(cfg *Config, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: inspect <pokemon-name>")
	}

	data, exists := cfg.CaughtPokemon[args[0]]

	if !exists {
		return fmt.Errorf("you haven't caught this Pokemon yet")
	}

	fmt.Printf("Name: %s\n", data.Name)
	fmt.Printf("Height: %d dm\n", data.Height)
	fmt.Printf("Weight: %d hg\n", data.Weight)
	fmt.Printf("Base Experience: %d\n", data.BaseExperience)

	return nil
}

func commandPokedex(cfg *Config, args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("usage: pokedex")
	}

	if len(cfg.CaughtPokemon) == 0 {
		fmt.Println("Your Pokedex is empty.")
		return nil
	}

	fmt.Println("Your Pokedex:")

	names := make([]string, 0, len(cfg.CaughtPokemon))

	for name := range cfg.CaughtPokemon {
		names = append(names, name)
	}

	sort.Strings(names)

	for _, name := range names {
		fmt.Printf(" - %s\n", name)
	}

	fmt.Printf("Total caught: %d\n", len(cfg.CaughtPokemon))

	return nil
}

func tryCatch(cfg *Config, pokemon Pokemon, roll int) bool {
	if roll >= 50 {
		return false
	}

	cfg.CaughtPokemon[pokemon.Name] = pokemon

	return true
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Show all commands",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display the next page of locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display the previous page of locations",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore",
			description: "Explore a location area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a caught Pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Display all caught Pokemon",
			callback:    commandPokedex,
		},
	}
}
