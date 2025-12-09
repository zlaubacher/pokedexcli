package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userInput := scanner.Text()

		cleanText := cleanInput(userInput)
		command := cleanText[0]
		fmt.Println("Your command was:", command)
	}
}
