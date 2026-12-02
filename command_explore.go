package main

import (
	"fmt"

	"github.com/ethanefung/pokedex/internal/pokeapi"
)

func commandExplore(cfg *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("Please provide a location identifier to explore")
	}
	baseURL := "https://pokeapi.co"
	path := fmt.Sprintf("/api/v2/location-area/%s", args[0])
	fullURL := baseURL + path
	body, err := cfg.Client.Get[pokeapi.LocationAreaResponse](fullURL)
	if err != nil {
		return fmt.Errorf("Get Error: %v", err)
	}
	fmt.Printf("Exploring %s\n", args[0])
	fmt.Println("Found Pokemon:")
	for _, encounter := range body.PokemonEncounters {
		fmt.Printf("- %s\n", encounter.Pokemon.Name)
	}

	return nil
}
