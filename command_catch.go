package main

import (
	"fmt"
	"math/rand"

	"github.com/ethanefung/pokedex/internal/pokeapi"
)

const MewtwosBaseExperience = 306

func commandCatch(cfg *config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("Please provide a Pokemon to catch")
	}
	baseURL := "https://pokeapi.co"
	path := fmt.Sprintf("/api/v2/pokemon/%s", args[0])
	fullURL := baseURL + path
	body, err := cfg.Client.Get[pokeapi.PokemonResponse](fullURL)
	if err != nil {
		return fmt.Errorf("Get Error: %v", err)
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", args[0])

	x := rand.Intn(MewtwosBaseExperience)
	if x+1 > body.BaseExperience {
		fmt.Printf("%s was caught!\n", args[0])
		cfg.Caught[args[0]] = body
	} else {
		fmt.Printf("%s escaped!\n", args[0])
	}
	return nil
}
