package main

import (
	"bufio"
	"fmt"
	"os"
)

func repl(conf *config) {
	var input string
	commands := getCommands()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Printf("Pokedex > ")
		scanner.Scan()
		input = scanner.Text()
		command, ok := commands[input]
		if ok {
			command.callback(conf)
		} else {
			fmt.Println("Unkown command")
		}
	}

}
