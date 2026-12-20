// Package minimumpathsum is LeetCode problem 64, Minimum Path Sum.
//
// Find the minimum path sum from the top left to the bottom right of a grid, moving only down or right.
//
// https://leetcode.com/problems/minimum-path-sum/
//
// Given a m x n grid filled with non-negative numbers, find a path from top left to bottom right, which minimizes the sum of all numbers along its path.
//
// Note: You can only move either down or right at any point in time.
//
// Constraints:
//
// - m == grid.length
// - n == grid[i].length
// - 1 <= m, n <= 200
// - 0 <= grid[i][j] <= 200
package minimumpathsum

func minPathSum(grid [][]int) int {
	// Approach: Use bottom-up DP in the grid itself, adding the smaller of the path sums from the cell below and the cell to the right.
	m, n := len(grid), len(grid[0])

	// Implement a bottom up dynamic programming solution (greedy),
	// using the existing grid as the DP table.

	// The last row is a special case: we can only move right
	for c := n - 2; c >= 0; c-- {
		grid[m-1][c] += grid[m-1][c+1]
	}

	for r := m - 2; r >= 0; r-- {
		// The last column is a special case: we can only move down
		grid[r][n-1] += grid[r+1][n-1]

		// The rest of the row can be filled in by taking the minimum
		// of the cell below and the cell to the right
		// and adding the current cell
		for c := n - 2; c >= 0; c-- {
			grid[r][c] += min(grid[r+1][c], grid[r][c+1])
		}
	}

	// The top left cell now contains the minimum path sum
	// from the top left to the bottom right
	return grid[0][0]
}
