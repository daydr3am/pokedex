package main

import (
	"bufio"
	"fmt"
	"os"

	"codeberg.org/jadnb/pokedex/internal/pokeapi"
	"codeberg.org/jadnb/pokedex/internal/pokedex"
)

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config, args []string) error
}

type config struct {
	pokeApiClient *pokeapi.PokeApiClient
	pokedex       *pokedex.Pokedex
}

var commands map[string]cliCommand

func commandExit(cfg *config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for _, entry := range commands {
		fmt.Println(entry.name+":", entry.description)
	}

	return nil
}

func commandMap(cfg *config, args []string) error {
	locations, err := cfg.pokeApiClient.NextLocations()
	if err != nil {
		return err
	}

	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}
	return nil
}

func commandMapb(cfg *config, args []string) error {
	locations, err := cfg.pokeApiClient.PreviousLocations()
	if err != nil {
		return err
	}

	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}
	return nil
}

func commandExplore(cfg *config, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("Expected 1 arguments got %v", len(args)-1)
	}
	result, err := cfg.pokeApiClient.GetLocation(args[1])
	if err != nil {
		return err
	}

	for _, encounter := range result.PokemonEncounters {
		fmt.Println(encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *config, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("Expected 1 arguments got %v", len(args)-1)
	}
	result, err := cfg.pokeApiClient.GetPokemon(args[1])
	if err != nil {
		return err
	}

	cfg.pokedex.Catch(result)
	return nil
}

func commandInspect(cfg *config, args []string) error {
	cfg.pokedex.Inspect(args[1])
	return nil
}

func commandPokdex(cfg *config, args []string) error {
	cfg.pokedex.CaughtPokemon()
	return nil
}

func registerCommands() {
	commands = map[string]cliCommand{
		"map": {
			name:        "map",
			description: "Shows the locations available",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Shows the locations available",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Shows all pokemons located in an area",
			callback:    commandExplore,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the pokedex",
			callback:    commandExit,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "show information about a caught pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "shows all the entries in your pokedex",
			callback:    commandPokdex,
		},
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	registerCommands()

	config := config{
		pokeApiClient: pokeapi.NewPokeClient(),
		pokedex:       pokedex.NewPokedex(),
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userCommand := scanner.Text()
		cleanedCommand := cleanInput(userCommand)
		val, ok := commands[cleanedCommand[0]]
		if ok {
			err := val.callback(&config, cleanedCommand)
			if err != nil {
				fmt.Printf("%v\n", err.Error())
			}
		} else {
			fmt.Println("Unkown command")
		}
	}
}
