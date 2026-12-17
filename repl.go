package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"pokedex/internal/pokecache"
)

func cleanInput(text string) []string {
	lower := strings.ToLower(text)
	words := strings.Fields(lower)

	return words
}

func startRepl() {
	url := "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20"

	cache := pokecache.NewCache(5 * time.Minute)

	ctx, cancel := context.WithCancel(context.Background())

	var wg sync.WaitGroup

	wg.Add(1)

	go func() {
		defer wg.Done()

		cache.RunCleanup(ctx, 10*time.Second)
	}()

	defer func() {
		cancel()
		wg.Wait()
	}()

	cfg := Config{
		NextURL:       &url,
		PreviousURL:   nil,
		Cache:         cache,
		CaughtPokemon: make(map[string]Pokemon),
		LocationURLs:  make(map[string]string),
	}

	scanner := bufio.NewScanner(os.Stdin)
	commands := getCommands()

	for {
		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			break
		}

		words := cleanInput(scanner.Text())

		if len(words) == 0 {
			continue
		}
		commandName := words[0]
		args := words[1:]

		command, exists := commands[commandName]

		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		err := command.callback(&cfg, args)

		if err != nil {
			fmt.Println(err)
			continue
		}

		if cfg.ShouldExit {
			return
		}
	}
}
