package main

import (
	"fmt"
	"time"

	"github.com/ethanefung/pokedex/internal/pokeapi"
)

func main() {
	commands := createCommands()
	caught := make(map[string]pokeapi.PokemonResponse)

	client := pokeapi.NewClient(5 * time.Minute)
	defer client.Close()

	nextMapURL := "https://pokeapi.co/api/v2/location-area"

	cfg := config{
		Commands:       commands,
		Client:         client,
		Caught:         caught,
		NextMapURL:     &nextMapURL,
		PreviousMapURL: nil,
	}

	fmt.Println("Welcome to the Pokedex!")
	commandHelp(&cfg)
	startRepl(&cfg)
}
