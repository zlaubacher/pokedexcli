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
		Client:  pokeapi.NewClient(5*time.Second, 5*time.Second),
		Pokedex: make(map[string]pokeapi.Pokemon),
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

		args := []string{}
		if len(cleanText) > 1 {
			args = cleanText[1:]
		}

		commands := getCommands()
		cmd, ok := commands[command]
		if !ok {
			fmt.Println("Unknown command")
			continue
		} else {
			err := cmd.callback(&cfg, args...)
			if err != nil {
				fmt.Println(err)
			}
		}
	}
}
