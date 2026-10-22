package main

import "fmt"

func commandMap(cfg *config, args []string) error {
	if cfg.nextURL == nil && cfg.previousURL != nil {
		fmt.Println("you're in the last page")
		return nil
	}
	err := fetchAndDisplayLocations(cfg, cfg.nextURL)
	if err != nil {
		return err
	}
	return nil
}
