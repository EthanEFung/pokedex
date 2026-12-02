package main

import "fmt"

func commandPokedex(cfg *config, _ ...string) error {
	if len(cfg.Caught) == 0 {
		return fmt.Errorf("No Pokemon have been caught yet.")
	}
	fmt.Println("Your Pokedex:")
	for name := range cfg.Caught {
		fmt.Printf("- %s\n", name)
	}
	return nil
}
