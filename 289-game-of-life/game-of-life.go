// Package gameoflife is LeetCode problem 289, Game of Life.
//
// Compute the next state of Conway's Game of Life on a board, in place.
//
// https://leetcode.com/problems/game-of-life/
//
// According to Wikipedia's article (https://en.wikipedia.org/wiki/Conway%27s_Game_of_Life): "The Game of Life, also known simply as Life, is a cellular automaton devised by the British mathematician John Horton Conway in 1970."
//
// The board is made up of an m x n grid of cells, where each cell has an initial state: live (represented by a 1) or dead (represented by a 0). Each cell interacts with its eight neighbors (https://en.wikipedia.org/wiki/Moore_neighborhood) (horizontal, vertical, diagonal) using the following four rules (taken from the above Wikipedia article):
//
// 1. Any live cell with fewer than two live neighbors dies as if caused by under-population.
// 2. Any live cell with two or three live neighbors lives on to the next generation.
// 3. Any live cell with more than three live neighbors dies, as if by over-population.
// 4. Any dead cell with exactly three live neighbors becomes a live cell, as if by reproduction.
//
// The next state of the board is determined by applying the above rules simultaneously to every cell in the current state of the m x n grid board. In this process, births and deaths occur simultaneously.
//
// Given the current state of the board, update the board to reflect its next state.
//
// Note that you do not need to return anything.
//
// Constraints:
//
// - m == board.length
// - n == board[i].length
// - 1 <= m, n <= 25
// - board[i][j] is 0 or 1.
//
// Follow up:
//
// - Could you solve it in-place? Remember that the board needs to be updated simultaneously: You cannot update some cells first and then use their updated values to update other cells.
// - In this question, we represent the board using a 2D array. In principle, the board is infinite, which would cause problems when the active area encroaches upon the border of the array (i.e., live cells reach the border). How would you address these problems?
package gameoflife

// Constants representing the states of cells.
const (
	dead = 0
	live = 1
)

// Directions array for neighbor coordinates relative to a cell
// Each pair represents [row offset, column offset].
var directions = [8][2]int{
	{-1, -1}, {-1, 0}, {-1, 1}, // Top-left, top, top-right
	{0, -1}, {0, 1}, // Left, right
	{1, -1}, {1, 0}, {1, 1}, // Bottom-left, bottom, bottom-right
}

func gameOfLife(board [][]int) {
	// Approach: Store each cell's next state in its second bit in a first pass, then shift every cell right in a second pass.
	m, n := len(board), len(board[0])

	// Helper function to determine the next state of a cell
	nextValue := func(r, c int) int {
		liveNeighbors := 0

		// Count live neighbors
		for _, d := range directions {
			if row, col := r+d[0], c+d[1]; -1 < row && row < m &&
				-1 < col && col < n &&
				board[row][col]&1 == live {
				liveNeighbors++
			}
		}

		// Apply Game of Life rules to determine the next state
		if board[r][c] == dead {
			if liveNeighbors == 3 {
				// 4. Any dead cell with exactly three live neighbors becomes a live cell, as if by reproduction.
				return live
			}

			return dead // stays dead
		}

		switch liveNeighbors {
		case // 1. Any live cell with fewer than two live neighbors dies as if caused by under-population.
			0, 1:
			return dead
		case // 2. Any live cell with two or three live neighbors lives on to the next generation.
			2, 3:
			return live
		default: // 3. Any live cell with more than three live neighbors dies, as if by over-population.
			return dead
		}
	}

	// First pass: Encode next state into the second bit of each cell
	for r := range m {
		for c := range n {
			if nextValue(r, c) == live {
				// Use bitwise OR to set the second least significant bit
				// 0 -> 2: Dead cell becoming live
				// 1 -> 3: Live cell staying live
				board[r][c] |= 2
			}
		}
	}

	// Second pass: Decode the next state from the second bit
	for r := range m {
		for c := range n {
			// Use right shift to extract the next state
			// 0 -> 0: Stays dead
			// 1 -> 0: Dies
			// 2 -> 1: Becomes live
			// 3 -> 1: Stays live
			board[r][c] >>= 1
		}
	}
}
