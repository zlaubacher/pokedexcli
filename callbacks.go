package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
)

func commandExit(cfg *Config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *Config, args ...string) error {
	fmt.Print(`Welcome to the Pokedex!
Usage:
`)
	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()

	return nil
}

func commandMap(cfg *Config, args ...string) error {
	var url string
	if cfg.Next == nil {
		url = "https://pokeapi.co/api/v2/location-area"
	} else {
		url = *cfg.Next
	}
	resp, err := cfg.Client.GetLocationAreas(url)
	if err != nil {
		return err
	}
	for _, loc := range resp.Results {
		fmt.Println(loc.Name)
	}
	fmt.Println()

	cfg.Next = resp.Next
	cfg.Previous = resp.Previous

	return nil
}

func commandMapb(cfg *Config, args ...string) error {
	if cfg.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	url := *cfg.Previous

	resp, err := cfg.Client.GetLocationAreas(url)
	if err != nil {
		return err
	}
	for _, loc := range resp.Results {
		fmt.Println(loc.Name)
	}
	fmt.Println()

	cfg.Next = resp.Next
	cfg.Previous = resp.Previous

	return nil
}

func commandExplore(cfg *Config, args ...string) error {
	if len(args) == 0 {
		fmt.Println("you must provide a location name")
		return nil
	}

	areaName := strings.Join(args, " ")

	resp, err := cfg.Client.GetLocation(areaName)
	if err != nil {
		return err
	}

	fmt.Println("Exploring " + areaName + "...")
	fmt.Println("Found Pokemon:")
	for _, enc := range resp.PokemonEncounters {
		fmt.Println(" - " + enc.Pokemon.Name)
	}
	fmt.Println()

	return nil
}

func commandCatch(cfg *Config, args ...string) error {
	if len(args) == 0 {
		fmt.Println("you must provide the name of the Pokemon you're trying to catch")
		return nil
	}

	pokemonName := strings.Join(args, "-")

	pokemon, err := cfg.Client.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	randomNumber := rand.Intn(100)

	var divisor float64
	if pokemon.BaseExperience >= 250 {
		divisor = 6.5
	} else {
		divisor = 4.0
	}

	catchChance := 100 - int(float64(pokemon.BaseExperience)/divisor)

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	if randomNumber < catchChance {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		cfg.Pokedex[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}
	fmt.Println()

	return nil
}

func commandInspect(cfg *Config, args ...string) error {
	if len(args) == 0 {
		fmt.Println("you must provide the name of the Pokemon you're trying to catch")
		return nil
	}

	pokemonName := strings.Join(args, "-")

	pokemon, ok := cfg.Pokedex[pokemonName]
	if !ok {
		fmt.Println("you have not caught that Pokemon")
		return nil
	}

	fmt.Println("Name:", pokemon.Name)
	fmt.Println("Height:", pokemon.Height)
	fmt.Println("Weight:", pokemon.Weight)
	fmt.Println("Base Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, pokemonType := range pokemon.Types {
		fmt.Printf("  -%s\n", pokemonType.Type.Name)
	}
	fmt.Println()

	return nil
}

func commandPokedex(cfg *Config, args ...string) error {
	if len(cfg.Pokedex) == 0 {
		fmt.Println("No Pokemon registered in the Pokedex. Search with the Map and Explore commands, then use the Catch command to add to its contents!")
	} else {
		fmt.Println("Your Pokedex:")
		for pokemonName := range cfg.Pokedex {
			fmt.Printf("  - %s\n", pokemonName)
		}
	}
	fmt.Println()

	return nil
}
