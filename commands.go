package main

import (
	"errors"
	"fmt"
	"os"
)

type cliCommand struct {
	name        string
	description string
	callback    func(c *config) error
}

func commandExit(c *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config) error {
	commands := getCommands()
	message := ("Welcome to the Pokedex!\nUsage:\n\n")
	for k, v := range commands {
		message += fmt.Sprintf("%s: %s\n", k, v.description)
	}
	fmt.Println(message)
	return nil
}

func commandMap(c *config) error {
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

func commandMapPrev(c *config) error {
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

func commandExplore(c *config) error{
	// pokemons, err := c.pokeApiClient.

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
			name: "explore",
			description: "Lists all pokemon that you can encounter in the area",
			callback: commandExplore,
		},

		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
	}

	return commands
}
