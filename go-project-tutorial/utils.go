package main

import "fmt"

func GetName() string{
	name := "Alice"

	fmt.Println("Welcome to Lenna's Casino")
	fmt.Printf("Enter your name: ",)
	_, err := fmt.Scanln(&name)
	if err != nil {
		fmt.Println("Error reading input:", err)
		return ""
	}
	fmt.Printf("Hello, %s! Welcome to Lenna's Casino.\n", name)
	return name
}

func GetBet(balance uint) uint {
	var bet uint
	for {
		fmt.Printf("Enter your bet, or 0 to quit (balance = $%d): ", balance)
		_, err := fmt.Scanln(&bet)
		if err != nil {
			fmt.Println("Invalid input, please enter a number.")
			continue
		}

		if bet > balance{
			fmt.Printf("You cannot bet more than your balance of $%d. Please enter a valid bet.\n", balance)
		} else{
			break
		}
	}
	return bet
}
