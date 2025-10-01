package main

import (
	"fmt"
	"os"

	"sudoku"
)

func main() {
	args := os.Args[1:] // Create a slice of our arguments
	var grid [9][9]int
	var examples [][9][9]int
	useExamples := false
	errorMsg := ""
	// Check for invalid inputs
	validInput := true
	if len(args) == 1 && args[0] == "--examples" {

		useExamples = true
		examples = [][9][9]int{
			// Example 1: Normal puzzle (should have a unique solution)
			{
				{0, 9, 6, 0, 4, 0, 0, 0, 1},
				{1, 0, 0, 0, 6, 0, 0, 0, 4},
				{5, 0, 4, 8, 1, 0, 3, 9, 0},
				{0, 0, 7, 9, 5, 0, 0, 4, 3},
				{0, 3, 0, 0, 8, 0, 0, 0, 0},
				{4, 0, 5, 0, 2, 3, 0, 1, 8},
				{0, 1, 0, 6, 3, 0, 0, 5, 9},
				{0, 5, 9, 0, 7, 0, 8, 3, 0},
				{0, 0, 3, 5, 9, 0, 0, 0, 7},
			},
			// Example 2: Empty grid (many possible solutions)
			{
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
			},
			// Example 3: Invalid grid (two 5s in the same row already) Expected: No solution
			{
				{5, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 5, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
			},
			// Example 4: Nearly complete valid puzzle (only 1 cell empty) Expected:  Unique solution
			{
				{5, 3, 4, 6, 7, 8, 9, 1, 2},
				{6, 7, 2, 1, 9, 5, 3, 4, 8},
				{1, 9, 8, 3, 4, 2, 5, 6, 7},
				{8, 5, 9, 7, 6, 1, 4, 2, 3},
				{4, 2, 6, 8, 5, 3, 7, 9, 1},
				{7, 1, 3, 9, 2, 4, 8, 5, 6},
				{9, 6, 1, 5, 3, 7, 2, 8, 4},
				{2, 8, 7, 4, 1, 9, 6, 3, 5},
				{3, 4, 5, 2, 8, 6, 1, 7, 0},
			},
			// Example 5: Invalid col (two 5s in the same col already) Expected: No solution
			{
				{5, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{5, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
			},
			// Example 6: Invalid row (two 5s in the same row already) Expected: No solution
			{
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{5, 0, 0, 0, 0, 0, 0, 0, 5},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
				{0, 0, 0, 0, 0, 0, 0, 0, 0},
			},
		}

		for _, grid := range examples {
			for i := 0; i < 9; i++ {
				for j := 0; j < 9; j++ {
					if grid[i][j] < 0 || grid[i][j] > 9 {
						fmt.Print("Invalid value, negative number or higher than 9, in one of your examples.")
						return
					}
				}
			}
		}
	} else {

		if len(args) == 9 {
			for _, arg := range args {
				// Stop the loop if you find an invalid input
				if !validInput {
					break
				}
				argRune := []rune(arg)

				if len(argRune) == 9 {
					for _, letter := range argRune {
						if !((letter >= '1' && letter <= '9') || letter == '.') {
							validInput = false
							errorMsg = "The input string arguments contain invalid characters."
							break
						}
					}
				} else {
					validInput = false
					errorMsg = "The length of the input argument is not valid."
				}
			}
		} else {
			validInput = false
			errorMsg = "The number of input arguments is not valid."
		}

		if !validInput {
			fmt.Println(errorMsg)
			return
		}

		// Transform the string input arguments to int
		for row, arg := range args {
			for col, letter := range arg {
				if letter == '.' {
					letter = '0'
				}
				grid[row][col] = int(letter - '0')

			}
		}
	}

	if useExamples {
		for pos, example := range examples {
			fmt.Printf("\n Runnig Sudoku No: %v \n", pos+1)
			if sudoku.StartPosValid(example) {
				sudoku.RunSolutions(example)
			}
		}
	} else {
		if sudoku.StartPosValid(grid) {
			sudoku.RunSolutions(grid)
		}
	}
}
