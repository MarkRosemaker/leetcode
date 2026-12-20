// Package sudokusolver is LeetCode problem 37, Sudoku Solver.
//
// Solve a Sudoku puzzle by filling the empty cells.
//
// https://leetcode.com/problems/sudoku-solver/
//
// Write a program to solve a Sudoku puzzle by filling the empty cells.
//
// A sudoku solution must satisfy all of the following rules:
//
// 1. Each of the digits 1-9 must occur exactly once in each row.
// 2. Each of the digits 1-9 must occur exactly once in each column.
// 3. Each of the digits 1-9 must occur exactly once in each of the 9 3x3 sub-boxes of the grid.
//
// The '.' character indicates empty cells.
//
// Constraints:
//
// - board.length == 9
// - board[i].length == 9
// - board[i][j] is a digit or '.'.
// - It is guaranteed that the input board has only one solution.
package sudokusolver

const (
	// The length of each side of the Sudoku board (9x9 grid).
	sudokuLen = 9
	// ASCII value for the character '1', used as the base for digit calculations.
	start = '1'
)

type (
	// Regions is a collection of 9 regions (rows, columns, or boxes) in Sudoku.
	Regions [sudokuLen]Region
	// Region tracks which digits (1-9) are present in a row, column, or box.
	Region [sudokuLen]bool
)

func solveSudoku(board [][]byte) {
	// Approach: Backtrack over the empty cells, trying each digit not yet used in the cell's row, column and box, and undoing on failure.
	// Track which digits are already present in each row, column, and 3x3 square
	rows := Regions{}
	columns := Regions{}
	squares := Regions{}

	// List of empty cells to fill, each as a pair of (row, column) indices
	empties := make([][2]int, 0, sudokuLen*sudokuLen)

	// Initialize the tracking structures based on the initial board state
	for r, boardRow := range board {
		for c, b := range boardRow {
			if b == '.' {
				empties = append(empties, [2]int{r, c})
				continue
			}

			digit := b - start
			rows[r][digit] = true
			columns[c][digit] = true
			squares[squareIndex(r, c)][digit] = true
		}
	}

	// backtrack is a recursive function that tries to fill the empty cells one by one.
	// i: the index in the empties slice indicating which empty cell to fill next.
	// Returns true if a valid solution is found, false otherwise.
	var backtrack func(idx int) bool

	backtrack = func(i int) bool {
		if i == len(empties) {
			return true
		}

		// Try to find the only possible digit for this cell
		r, c := empties[i][0], empties[i][1]
		for digit := range sudokuLen {
			// Skip if the digit is already used in the current row, column, or 3x3 square
			if rows[r][digit] || columns[c][digit] || squares[squareIndex(r, c)][digit] {
				continue
			}

			// Place the digit
			board[r][c] = byte(start + digit)
			rows[r][digit] = true
			columns[c][digit] = true
			squares[squareIndex(r, c)][digit] = true

			if backtrack(i + 1) {
				return true
			}

			// Undo
			board[r][c] = '.'
			rows[r][digit] = false
			columns[c][digit] = false
			squares[squareIndex(r, c)][digit] = false
		}

		return false
	}

	backtrack(0)
}

// squareIndex returns the index (0-8) of the 3x3 subgrid (square) in a Sudoku board
// that contains the cell at row r and column c. The Sudoku board is divided into
// nine 3x3 squares, indexed from left to right, top to bottom.
func squareIndex(r, c int) int { return (r/3)*3 + c/3 }
