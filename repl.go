package main

import "strings"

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
