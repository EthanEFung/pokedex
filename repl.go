package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/ethanefung/pokedex/internal/pokeapi"
)

type config struct {
	Client         pokeapi.Client
	Commands       map[string]cliCommand
	Caught         map[string]pokeapi.PokemonResponse
	NextMapURL     *string
	PreviousMapURL *string
}

type cliCommand struct {
	description string
	callback    func(cfg *config, args ...string) error
}

func createCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			description: "Displays the next 20 location areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			description: "Displays the previous 20 location areas in the Pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			description: "Displays information about a specific location area",
			callback:    commandExplore,
		},
		"catch": {
			description: "Attempt to catch a Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			description: "Displays information about a caught Pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			description: "Displays a list of caught Pokemon",
			callback:    commandPokedex,
		},
	}
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\nPokedex > ")
		if scanner.Scan() {
			input := scanner.Text()
			cleaned := cleanInput(input)
			cmd, ok := cfg.Commands[cleaned[0]]
			if !ok {
				fmt.Println("Unknown command")
				continue
			}
			if err := cmd.callback(cfg, cleaned[1:]...); err != nil {
				fmt.Println(err)
				continue
			}
		}
		if scanner.Err() != nil {
			fmt.Println("Error reading input:", scanner.Err())
			break
		}
	}
}

func cleanInput(text string) []string {
	result := []string{}
	for word := range strings.FieldsSeq(text) {
		cleaned := strings.ToLower(word)
		result = append(result, cleaned)
	}
	return result
}
