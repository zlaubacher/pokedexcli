package main

import (
	"strings"

	"github.com/zlaubacher/pokedexcli/internal/pokeapi"
)

type Config struct {
	Next     *string
	Previous *string
	Client   pokeapi.Client
	Pokedex  map[string]pokeapi.Pokemon
}

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	text = strings.TrimSpace(text)
	words := strings.Fields(text)
	return words
}
