// Package twistedmirrorpathcount is LeetCode problem 3665, Twisted Mirror Path Count.
//
// Return the number of paths across a grid moving right or down, where mirrors turn the robot.
//
// https://leetcode.com/problems/twisted-mirror-path-count/
//
// Given an m x n binary grid `grid` where:
//
// - grid[i][j] == 0 represents an empty cell, and
// - grid[i][j] == 1 represents a mirror.
//
// A robot starts at the top-left corner of the grid (0, 0) and wants to reach the bottom-right corner (m - 1, n - 1). It can move only right or down. If the robot attempts to move into a mirror cell, it is reflected before entering that cell:
//
// - If it tries to move right into a mirror, it is turned down and moved into the cell directly below the mirror.
// - If it tries to move down into a mirror, it is turned right and moved into the cell directly to the right of the mirror.
//
// If this reflection would cause the robot to move outside the grid boundaries, the path is considered invalid and should not be counted.
//
// Return the number of unique valid paths from (0, 0) to (m - 1, n - 1).
//
// Since the answer may be very large, return it modulo 10^9 + 7.
//
// Note: If a reflection moves the robot into a mirror cell, the robot is immediately reflected again based on the direction it used to enter that mirror: if it entered while moving right, it will be turned down; if it entered while moving down, it will be turned right. This process will continue until either the last cell is reached, the robot moves out of bounds or the robot moves to a non-mirror cell.
//
// Constraints:
//
// - m == grid.length
// - n == grid[i].length
// - 2 <= m, n <= 500
// - grid[i][j] is either 0 or 1.
// - grid[0][0] == grid[m - 1][n - 1] == 0
package twistedmirrorpathcount

const (
	divisor       = 1_000_000_007
	numDirections = 2
)

// Position is a cell, as its row and column.
type Position [numDirections]int

func uniquePaths(grid [][]int) int {
	// Approach: Use DP over the grid, pushing each cell's path count right and down and switching direction at mirrors until a free cell.
	m, n := len(grid), len(grid[0])

	// dp[i][j] = number of ways to reach (i, j)
	dp := make([][]int, m)
	for i := range dp {
		dp[i] = make([]int, n)
	}

	// Base case, only 1 way to reach the starting cell
	dp[0][0] = 1

	boundary := Position{m, n}

	for i := range m {
		for j := range n {
			// Skip mirror cells
			if grid[i][j] == 1 {
				continue
			}

			// The robot can move in two directions
			for dir := range numDirections {
				pos := Position{i, j}
				pos[dir]++ // Move in the current direction

				// Move until hitting a boundary or a mirror
				for ; pos[dir] < boundary[dir]; pos[dir]++ {
					if grid[pos[0]][pos[1]] == 0 {
						// Valid cell, add paths
						dp[pos[0]][pos[1]] += dp[i][j] % divisor
						break
					}

					// There is a mirror, switch direction and continue
					dir = 1 - dir
				}
			}
		}
	}

	return dp[m-1][n-1] % divisor
}
