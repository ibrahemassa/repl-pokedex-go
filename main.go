package main

import (
	"strings"
	"time"

	"github.com/ibrahemassa/pokedex/internal/pokeApi"
	"github.com/ibrahemassa/pokedex/internal/pokecache"
)

var cache = pokecache.NewCache(5 * time.Second)

type config struct {
	next          string
	previous      string
	pokeApiClient pokeApi.Client
	caughtPokemon map[string]pokeApi.Pokemon
}

func cleanInput(text string) []string {
	var clean []string
	text = strings.TrimSpace(text)
	text = strings.ToLower(text)
	clean = strings.Fields(text)

	return clean
}

func main() {
	pokeApiClient := pokeApi.NewClient(5*time.Second, 5*time.Minute)
	conf := &config{next: "https://pokeapi.co/api/v2/location-area", pokeApiClient: pokeApiClient, 		caughtPokemon: map[string]pokeApi.Pokemon{},}
	repl(conf)
}
