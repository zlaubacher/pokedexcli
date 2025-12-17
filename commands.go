package main

type cliCommand struct {
	name        string
	description string
	callback    func(*Config) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Show a list of locations. First call shows first page, subsequent shows proceeding pages.",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Show the previous page's list of locations",
			callback:    commandMapb,
		},
	}
}
