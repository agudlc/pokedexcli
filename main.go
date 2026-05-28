package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		// if !next {
		// 	if err := scanner.Err(); err != nil {
		// 		fmt.Print(fmt.Errorf("Error scanning the input: %w", err))
		// 	}
		// 	break
		// }
		command := cleanInput(scanner.Text())[0]
		fmt.Printf("Your command was: %s\n", command)
	}
}
