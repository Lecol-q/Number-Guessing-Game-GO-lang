package main

/*
Welcome to the Number Guessing Game!
I'm thinking of a number between 1 and 100.
You have 5 chances to guess the correct number.

Please select the difficulty level:
1. Easy (10 chances)
2. Medium (5 chances)
3. Hard (3 chances)

Enter your choice: 2

Great! You have selected the Medium difficulty level.
Let's start the game!

Enter your guess: 50
Incorrect! The number is less than 50.

Enter your guess: 25
Incorrect! The number is greater than 25.

Enter your guess: 35
Incorrect! The number is less than 35.

Enter your guess: 30
Congratulations! You guessed the correct number in 4 attempts.
*/

import (
	"fmt"
	"math/rand"
)

func main() {
	fmt.Println("Welcome to 'Guessing Game' made with GO language")

	// main game loop
	for {
		var choice int

		fmt.Println("Select an Option!")
		fmt.Println("0. Quit")
		fmt.Println("1. Play Game")
		fmt.Scanln(&choice)

		if choice == 1 {
			var guess int

			fmt.Println("Guess a number from 1-10")
			fmt.Scanln(&guess)
			fmt.Println("Results")
			fmt.Println("-----------------")
			randNum(guess)
		} else if choice == 0 {
			fmt.Println("Bye bye!")
			break
		}
	}
}

// random num func
func randNum(guess int) {
	randomNumber := rand.Intn(10)
	if randomNumber == guess {
		fmt.Printf("You win! The number was %d\n", randomNumber)
	} else {
		fmt.Printf("You lost... The number was %d\n", randomNumber)
	}
}
