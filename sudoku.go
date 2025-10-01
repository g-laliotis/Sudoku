package sudoku

import "fmt"

func SudokuSolver(grid *[9][9]int, count *int, solutionGrid *[9][9]int) {
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if grid[row][col] == 0 {
				for num := 1; num <= 9; num++ {
					if IsValid(grid, row, col, num) {
						grid[row][col] = num
						SudokuSolver(grid, count, solutionGrid)
						grid[row][col] = 0 // backtrack
						if *count > 1 {
							return // stop early if more than one solution
						}
					}
				}
				return // no valid number found
			}
		}
	}

	// found solution
	*count++
	if *count == 1 {
		// Copying the first solution
		for i := 0; i < 9; i++ {
			for j := 0; j < 9; j++ {
				solutionGrid[i][j] = grid[i][j]
			}
		}
	}
}

func IsValid(grid *[9][9]int, row, col, num int) bool {
	// Check if number is in the row
	for c := 0; c < 9; c++ {
		if c != col && grid[row][c] == num {
			return false
		}
	}

	// Check if number is in the col
	for r := 0; r < 9; r++ {
		if r != row && grid[r][col] == num {
			return false
		}
	}

	// Check if number is in 3x3 box
	startRow := row - row%3
	startCol := col - col%3
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if (startRow+r != row || startCol+c != col) && grid[startRow+r][startCol+c] == num {
				return false
			}
		}
	}
	return true
}

func RunSolutions(grid [9][9]int) {
	count := 0
	var solutionGrid [9][9]int

	SudokuSolver(&grid, &count, &solutionGrid)

	if count == 0 {
		fmt.Println("no solution")
	} else if count > 1 {
		fmt.Println("multiple solutions")
	} else {
		fmt.Println("Sudoku has the following unique solution:")
		for _, str := range solutionGrid {
			fmt.Println(str)
		}
	}
}

func StartPosValid(grid [9][9]int) bool {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if grid[i][j] > 0 && grid[i][j] < 10 {
				if !IsValid(&grid, i, j, grid[i][j]) {
					fmt.Println("Your starting sudoku numbers are not valid.")
					return false
				}
			}
		}
	}
	return true
}
