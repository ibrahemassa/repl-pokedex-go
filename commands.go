package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
)

type cliCommand struct {
	name        string
	description string
	callback    func(c *config, parmeters *string) error
}

func commandExit(c *config, parmeters *string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config, parmeters *string) error {
	commands := getCommands()
	message := ("Welcome to the Pokedex!\nUsage:\n\n")
	for k, v := range commands {
		message += fmt.Sprintf("%s: %s\n", k, v.description)
	}
	fmt.Println(message)
	return nil
}

func commandMap(c *config, parmeters *string) error {
	locations, err := c.pokeApiClient.GetLocations(c.next)

	if err != nil {
		fmt.Println("This is the real world there's no pokemon dude!")
		return err
	}

	c.next = locations.Next
	c.previous = locations.Previous

	for _, loc := range locations.Results {
		fmt.Println(loc.Name)
	}
	fmt.Println()

	return nil
}

func commandMapPrev(c *config, parmeters *string) error {
	if c.previous == "" {
		return errors.New("You're on the first page!")
	}
	locations, err := c.pokeApiClient.GetLocations(c.previous)

	if err != nil {
		fmt.Println("This is the real world there's no pokemon dude!")
		return err
	}

	c.next = locations.Next
	c.previous = locations.Previous

	for _, loc := range locations.Results {
		fmt.Println(loc.Name)
	}
	fmt.Println()

	return nil
}

func commandExplore(c *config, parmeters *string) error {
	fmt.Printf("Exploring %s...\n", *parmeters)
	pokemonsData, err := c.pokeApiClient.GetPokemonArea(*parmeters)
	if err != nil {
		return err
	}

	var pokemons []string
	err = json.Unmarshal(pokemonsData, &pokemons)
	fmt.Println("Found Pokemon:")
	for i := range pokemons {
		fmt.Printf("-%s\n", pokemons[i])
	}

	return nil
}

func isCaught(exp int) bool{
	exp = max(exp, 2)
	num := rand.IntN(exp) + 1
	return num > 35
}

func commandCatch(c *config, parmeters *string) error{
	fmt.Printf("Throwing a Pokeball at %s...\n", *parmeters)
	pokemon, err := c.pokeApiClient.GetPokemon(*parmeters)
	if err != nil {
		return err
	}

	if isCaught(pokemon.Exp) {
		fmt.Printf("%s was caught!\n", *parmeters)
		c.caughtPokemon[*parmeters] = *pokemon
		return nil
	} 
	fmt.Printf("%s escaped!\n", *parmeters)

	return nil
}

func commandInspect(cfg *config, parmeters *string) error {
	name := *parmeters
	pokemon, ok := cfg.caughtPokemon[name]
	if !ok {
		return errors.New("you have not caught that pokemon")
	}

	fmt.Println("Name:", pokemon.Name)
	fmt.Println("Height:", pokemon.Height)
	fmt.Println("Weight:", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, typeInfo := range pokemon.Types {
		fmt.Println("  -", typeInfo.Type.Name)
	}
	return nil
}

func commandPokedex(c *config, parmeters *string) error{
	fmt.Println("Your Pokedex:")
	for k, _ := range c.caughtPokemon{
		fmt.Printf("- %s\n", k)
	}

	return nil
}

func getCommands() map[string]cliCommand {
	commands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},

		"map": {
			name:        "map",
			description: "Lists the next 20 map locations",
			callback:    commandMap,
		},

		"mapb": {
			name:        "mapb",
			description: "Lists the previous 20 map locations",
			callback:    commandMapPrev,
		},

		"explore": {
			name:        "explore <area-name>",
			description: "Lists all pokemon that you can encounter in the area",
			callback:    commandExplore,
		},

		"catch": {
			name: "catch <pokemon-name>",
			description: "Catch a pokemon!",
			callback: commandCatch,
		},

		"inspect": {
			name: "inspect <pokemon-name>",
			description: "inspect a pokemon!",
			callback: commandInspect,
		},

		"pokedex": {
			name:        "pokedex",
			description: "Lists all caught pokemon",
			callback:    commandPokedex,
		},

		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
	}

	return commands
}
