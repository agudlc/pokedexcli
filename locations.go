package main

import (
	"fmt"
)

func fetchAndDisplayLocations(cfg *config, url *string) error {
	areas, err := cfg.client.GetLocationAreas(url)
	if err != nil {
		return err
	}
	cfg.nextURL = areas.Next
	cfg.previousURL = areas.Previous
	for _, area := range areas.LocationAreas {
		fmt.Println(area.Name)
	}
	return nil
}
