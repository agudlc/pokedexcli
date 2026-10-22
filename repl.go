package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	// return strings.Fields(strings.ToLower(text))
	text = strings.ToLower(text)
	var words []string

	start := -1
	for i, ch := range text {
		if ch != ' ' && start == -1 {
			start = i
		} else if start != -1 && ch == ' ' {
			words = append(words, text[start:i])
			start = -1
		}
	}
	if start != -1 {
		words = append(words, text[start:])
	}

	return words
}

func startRpl(cfg *config) error {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}
		command := words[0]
		storedCommand, exists := cfg.supportedCommands[command]
		if exists {
			err := storedCommand.callback(cfg, words[1:])
			if err != nil {
				fmt.Print(fmt.Errorf("Error executing the command: %w\n", err))
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}
