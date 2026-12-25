// Package numberofislands is LeetCode problem 200, Number of Islands.
//
// Return the number of islands in a 2D binary grid where '1' represents land and '0' represents water.
//
// https://leetcode.com/problems/number-of-islands/
//
// Given an m x n 2D binary grid `grid` which represents a map of '1's (land) and '0's (water), return the number of islands.
//
// An island is surrounded by water and is formed by connecting adjacent lands horizontally or vertically. You may assume all four edges of the grid are all surrounded by water.
//
// Constraints:
//
// - m == grid.length
// - n == grid[i].length
// - 1 <= m, n <= 300
// - grid[i][j] is '0' or '1'.
package numberofislands

func numIslands(grid [][]byte) int {
	// Approach: Use depth-first search (DFS) to traverse and mark all connected lands as seen.
	m := len(grid)
	n := len(grid[0])

	numIslands := 0

	var dp func(i, j int)

	dp = func(i, j int) {
		if grid[i][j] == '0' {
			return
		}

		grid[i][j] = '0' // mark as seen

		// check all neighboring tiles
		if 0 < i {
			dp(i-1, j)
		}

		if 0 < j {
			dp(i, j-1)
		}

		if i+1 < m {
			dp(i+1, j)
		}

		if j+1 < n {
			dp(i, j+1)
		}
	}

	// make sure to check all land
	for i := range m {
		for j := range n {
			if grid[i][j] == '0' {
				continue
			}

			// we discovered new land
			numIslands++

			// check all connected tiles
			dp(i, j)
		}
	}

	return numIslands
}
