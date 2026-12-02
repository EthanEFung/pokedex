package main

import (
	"fmt"
	"slices"
)

func commandHelp(cfg *config, _ ...string) error {
	fmt.Println("Usage:")
	fmt.Println()
	names := make([]string, 0, len(cfg.Commands))
	for name := range cfg.Commands {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		cmd := cfg.Commands[name]
		fmt.Printf("%s: %s\n", name, cmd.description)
	}
	return nil
}
