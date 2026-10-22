package main

import (
	"fmt"
)

func commandExplore(cfg *config, args []string) error {
	if len(args) == 0 {
		fmt.Println("You need to indicate a Location Area after the command!\n Like this: explore 'Location Area'")
		return fmt.Errorf("Missing the first argument for the command\n")
	}
	locationArea := args[0]
	fmt.Printf("Exploring %v...\n", locationArea)
	pokemons, err := cfg.client.GetLocationAreaPokemons(locationArea)
	if err != nil {
		return err
	}
	fmt.Println("Found Pokemon:")
	for _, pokemon := range pokemons.PokemonEncounters {
		fmt.Printf(" - %v\n", pokemon.Pokemon.Name)
	}
	return nil
}
