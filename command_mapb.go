package main

import "fmt"

func commandMapb(cfg *config, args []string) error {
	if cfg.previousURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	err := fetchAndDisplayLocations(cfg, cfg.previousURL)
	if err != nil {
		return err
	}
	return nil
}
