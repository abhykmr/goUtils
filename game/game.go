// game/Game.go
package game

import (
	"fmt"
	"math/rand"
	// "time"
)

// GuessingGame is a simple number guessing game.
// The name is capitalized to be exported
func GuessingGame() {
	//Seed the random number generator
	// rand.Seed(time.Now().UnixNano())
	secretNumber := rand.Intn(100) + 1 // A random number between  1 to 100
	var guess int

	fmt.Println("------- Number Guessing Game --------")
	fmt.Println("I've picked a random number between 1 and 100. Can you guess it?")

	// a loop for the game attempts

	for {
		fmt.Print("Enter your guess: ")
		fmt.Scanln(&guess)

		// Conditions to check the game
		if guess < secretNumber {
			fmt.Println("Too low! Try again.")
		} else if guess > secretNumber {
			fmt.Println("Too high! Try again.")
		} else {
			fmt.Println("You got it! The number was", secretNumber)
			break // Exit the  loop on correct guess
		}
	}

}
