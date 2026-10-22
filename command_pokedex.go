package main

import "fmt"

func commandPokedex(cfg *config, args []string) error {
	if len(cfg.catchedPokemons) == 0 {
		fmt.Println("Your Pokedex is empty!")
		return nil
	}
	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.catchedPokemons {
		fmt.Printf(" - %s\n", pokemon.Name)
	}
	return nil
}
