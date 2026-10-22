package main

import (
	"fmt"
)

func commandCatch(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("Missing the command argument for the pokemon!\nYou can run it like this: catch 'Pokemon Name'")
	}
	pokemonName := args[0]
	pokemon, err := cfg.client.GetAPokemon(pokemonName)
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	isCatched := TryToGetIt(pokemon.BaseExperience)
	if !isCatched {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return nil
	}
	fmt.Printf("%s was caught!\n", pokemon.Name)
	cfg.catchedPokemons[pokemon.Name] = pokemon
	fmt.Println("You may now inspect it with the inspect command.")
	return nil
}
