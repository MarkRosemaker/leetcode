// Package validsudoku is LeetCode problem 36, Valid Sudoku.
//
// Determine if a partially filled 9 x 9 Sudoku board is valid.
//
// https://leetcode.com/problems/valid-sudoku/
//
// Determine if a 9 x 9 Sudoku board is valid. Only the filled cells need to be validated according to the following rules:
//
// 1. Each row must contain the digits 1-9 without repetition.
// 2. Each column must contain the digits 1-9 without repetition.
// 3. Each of the nine 3 x 3 sub-boxes of the grid must contain the digits 1-9 without repetition.
//
// Note:
//
// - A Sudoku board (partially filled) could be valid but is not necessarily solvable.
// - Only the filled cells need to be validated according to the mentioned rules.
//
// Constraints:
//
// - board.length == 9
// - board[i].length == 9
// - board[i][j] is a digit 1-9 or '.'.
package validsudoku

func isValidSudoku(board [][]byte) bool {
	// Approach: Check every row, column and 3x3 box for repeated digits using a set of digits seen.
	//  1. Each row must contain the digits `1-9` without repetition.
	for _, row := range board {
		if !isValidSequence(row) {
			return false
		}
	}

	//  2. Each column must contain the digits `1-9` without repetition.
	for col := range 9 {
		if !isValidSequence([]byte{
			board[0][col], board[1][col], board[2][col],
			board[3][col], board[4][col], board[5][col],
			board[6][col], board[7][col], board[8][col],
		}) {
			return false
		}
	}

	//  3. Each of the nine `3 x 3` sub-boxes of the grid must contain the digits `1-9` without repetition.
	for i := range 3 {
		for j := range 3 {
			if !isValidSequence([]byte{
				board[3*i][3*j], board[3*i+1][3*j], board[3*i+2][3*j],
				board[3*i][3*j+1], board[3*i+1][3*j+1], board[3*i+2][3*j+1],
				board[3*i][3*j+2], board[3*i+1][3*j+2], board[3*i+2][3*j+2],
			}) {
				return false
			}
		}
	}

	return true
}

func isValidSequence(seq []byte) bool {
	seen := make(map[byte]bool, 9)
	for _, b := range seq {
		if b == '.' {
			continue
		}

		if seen[b] {
			return false // already seen this digit
		}

		seen[b] = true
	}

	return true
}
