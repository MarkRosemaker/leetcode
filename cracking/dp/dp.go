// Package dp holds dynamic programming: Fibonacci numbers and paths through a grid.
package dp

func fib(n int) int {
	if n < 1 {
		return 0
	}

	if n == 1 {
		return 1
	}

	memo := make([]int, n) // O(n) space
	memo[0] = 1
	memo[1] = 1

	return fibHelper(n-1, memo)
}

func fibHelper(n int, memo []int) int {
	if memo[n] > 0 {
		return memo[n]
	}

	memo[n] = fibHelper(n-1, memo) + fibHelper(n-2, memo)

	return memo[n]
}

// countPaths counts the paths from (row, col) to the grid's bottom right corner,
// moving right or down through open squares, remembering the counts in paths.
func countPaths(grid [][]bool, row, col int, paths [][]int) int {
	if row >= len(grid) || col >= len(grid[row]) || !grid[row][col] {
		return 0 // is not a valid square
	}

	if row == len(grid)-1 && col == len(grid[0])-1 {
		return 1 // reached the end
	}

	if paths[row][col] > 0 {
		return paths[row][col] // already calculated
	}

	paths[row][col] = countPaths(grid, row+1, col, paths) + countPaths(grid, row, col+1, paths)

	return paths[row][col]
}
