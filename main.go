// package main
package main

import (
	"fmt"

	"github.com/abhykmr/goUtils/calculator"
	"github.com/abhykmr/goUtils/game"
)

func main() {
	var choice int

	// An infinite loop show the menu until the user exits
	for {
		// printing the menu
		fmt.Println("\n--- goUtils CLI ---")
		fmt.Println("1. Simple Calulator")
		fmt.Println("2. Number Guessing Game")
		fmt.Println("3. Exit")
		fmt.Println("Enter your choice: ")

		// Getting the user choice
		fmt.Scanln(&choice)

		// a switch statement to decide what to do
		switch choice {
		case 1:
			calculator.Calculator()
		case 2:
			game.GuessingGame()
		case 3:
			fmt.Println("Goodbye!")
			return // Exits the main function, thus ending the program
		default:
			fmt.Println("Invalid choice. Please try again.")
		}
	}

}
