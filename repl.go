package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func repl(conf *config) {
	var input string
	commands := getCommands()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Printf("Pokedex > ")
		scanner.Scan()
		input = scanner.Text()
		input := strings.SplitN(input, " ", 2)
		command, ok := commands[input[0]]
		if ok {
			if len(input) > 1 {
				command.callback(conf, &input[1])
			} else {
				command.callback(conf, nil)
			}
		} else {
			fmt.Println("Unkown command")
		}
	}

}
