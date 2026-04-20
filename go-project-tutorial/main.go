package main

import (
	"fmt"
)

func checkWin(spin [][]string,  multipliers map[string]uint) []uint {
	lines := []uint{}

	for _, row := range spin{
		win := true
		checkSymbol := row[0]
		for _, symbol := range row[1:3]{
			if checkSymbol != symbol{
				win = false
				break
			}
		}
		if win {
			lines = append(lines,multipliers[checkSymbol])
		} else {
			lines = append(lines, 0)
		}
	}
	return lines
}

func main() {

	// Symbols rate
	symbols := map[string]uint {
		"A": 4,
		"B": 8,
		"C": 12,
		"D": 20,
	}

	//Reward multiplier
	multipliers := map[string]uint{
		"A": 20,
		"B": 10,
		"C":  5,
		"D": 2,
	}
	symbolArray := GenerateSymbolArray(symbols)
	
	var balance uint = 1000
	GetName()
	
	for balance > 0 {
		bet := GetBet(balance)
		if bet == 0{
			break
		}
		balance -= bet
		spin := GetSpin(symbolArray, 3, 3)
		PrintSpin(spin)
		winningLines := checkWin(spin, multipliers)
		for i, multi := range winningLines {
			win := bet * multi
			balance += win
			if win > 0 {
				fmt.Printf("Congratulations! You won $%d, (%dx) on line %d.\n", win, multi, i+1)
			}

		}
	}
	fmt.Printf("Thank you for playing! Your final balance is $%d.\n", balance)
}