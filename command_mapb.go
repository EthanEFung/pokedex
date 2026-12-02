package main

import (
	"fmt"

	"github.com/ethanefung/pokedex/internal/pokeapi"
)

func commandMapb(cfg *config, _ ...string) error {
	if cfg.PreviousMapURL == nil {
		return fmt.Errorf("You're on the first page")
	}
	body, err := cfg.Client.Get[pokeapi.LocationListResponse](*cfg.PreviousMapURL)
	if err != nil {
		return fmt.Errorf("Get Error: %v", err)
	}
	cfg.NextMapURL, cfg.PreviousMapURL = body.Next, body.Previous
	for _, result := range body.Results {
		fmt.Println(result.Name)
	}
	return nil
}
