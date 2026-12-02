package main

import "fmt"

func commandInspect(cfg *config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("Please provide a caught Pokemon to inspect.")
	}
	name := args[0]
	if p, ok := cfg.Caught[name]; ok {
		fmt.Printf("Name: %s\n", p.Name)
		fmt.Printf("Height: %d\n", p.Height)
		fmt.Printf("Weight: %d\n", p.Weight)
		fmt.Println("Stats:")
		for _, s := range p.Stats {
			fmt.Printf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
		}
		fmt.Println("Types:")
		for _, t := range p.Types {
			fmt.Printf("  - %s\n", t.Type.Name)
		}

	} else {
		return fmt.Errorf("%s has not been caught yet.", name)
	}
	return nil
}
