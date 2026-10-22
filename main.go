package main

import (
	"time"

	pokeapi "github.com/agudlc/pokedexcli/api"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

type config struct {
	supportedCommands map[string]cliCommand
	nextURL           *string
	previousURL       *string
	client            *pokeapi.Client
	cache             *pokeapi.Cache
	catchedPokemons   map[string]pokeapi.Pokemon
}

func main() {
	newCache := pokeapi.NewCache(10 * time.Minute)
	newClient := pokeapi.NewClient(5*time.Second, newCache)
	configState := &config{
		supportedCommands: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
			"help": {
				name:        "help",
				description: "Shows the available commands",
				callback:    commandHelp,
			},
			"map": {
				name:        "map",
				description: "Shows the location areas loading 20 more each time",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Shows the previous loaded location areas 20 each time",
				callback:    commandMapb,
			},
			"explore": {
				name:        "explore",
				description: "Shows the pokemons in the indicated area. Enter a location area after the explore command",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "Try to catch a pokemon! Enter the pokemon name after the command",
				callback:    commandCatch,
			},
			"inspect": {
				name:        "inspect",
				description: "Shows the indicated pokemon details if you catched previously",
				callback:    commandInspect,
			},
			"pokedex": {
				name:        "pokedex",
				description: "Shows your catched pokemons",
				callback:    commandPokedex,
			},
		},
		nextURL:         nil,
		previousURL:     nil,
		client:          newClient,
		catchedPokemons: map[string]pokeapi.Pokemon{},
	}
	startRpl(configState)
}
