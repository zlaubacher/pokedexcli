package main

type cliCommand struct {
	name        string
	description string
	callback    func(*Config, ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex.",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message.",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Show a list of locations. First call shows first page, subsequent shows proceeding pages.",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Show the previous page's list of locations.",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore <area_name>",
			description: "Explore a location and list its Pokemon.",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon_name>",
			description: "Performs a check to see if the Pokemon is caught and added to the Pokedex.",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon_name>",
			description: "displays detailed information on the requested Pokemon.",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "displays a list of all of the Pokemon that have been caught in the current session",
			callback:    commandPokedex,
		},
	}
}
