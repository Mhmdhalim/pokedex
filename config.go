package main

import "pokedex/internal/pokecache"

type Config struct {
	NextURL       *string
	PreviousURL   *string
	Cache         *pokecache.Cache
	CaughtPokemon map[string]Pokemon
	LocationURLs  map[string]string
	ShouldExit    bool
}
