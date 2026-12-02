package main

import (
	"fmt"

	"github.com/ethanefung/pokedex/internal/pokeapi"
)

func commandMap(cfg *config, _ ...string) error {
	if cfg.NextMapURL == nil {
		return fmt.Errorf("you're on the last page")
	}
	body, err := cfg.Client.Get[pokeapi.LocationListResponse](*cfg.NextMapURL)
	if err != nil {
		return fmt.Errorf("Get Error: %v", err)
	}
	cfg.NextMapURL, cfg.PreviousMapURL = body.Next, body.Previous
	for _, result := range body.Results {
		fmt.Println(result.Name)
	}
	return nil
}
