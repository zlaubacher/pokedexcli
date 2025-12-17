package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/zlaubacher/pokedexcli/internal/pokeapi"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	cfg := Config{
		Client: pokeapi.NewClient(5*time.Second, 5*time.Second),
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := scanner.Text()

		cleanText := cleanInput(userInput)
		if len(cleanText) == 0 {
			continue
		}
		command := cleanText[0]

		commands := getCommands()
		cmd, ok := commands[command]
		if !ok {
			fmt.Println("Unknown command")
			continue
		} else {
			err := cmd.callback(&cfg)
			if err != nil {
				fmt.Println(err)
			}
		}
	}
}
