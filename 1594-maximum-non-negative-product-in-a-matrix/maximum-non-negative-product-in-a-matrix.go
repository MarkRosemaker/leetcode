// Package maximumnonnegativeproductinamatrix is LeetCode problem 1594, Maximum Non Negative Product in a Matrix.
//
// Return the maximum non-negative product of a path from the top left to the bottom right of a grid, or -1.
//
// https://leetcode.com/problems/maximum-non-negative-product-in-a-matrix/
//
// You are given a m x n matrix grid. Initially, you are located at the top-left corner (0, 0), and in each step, you can only move right or down in the matrix.
//
// Among all possible paths starting from the top-left corner (0, 0) and ending in the bottom-right corner (m - 1, n - 1), find the path with the maximum non-negative product. The product of a path is the product of all integers in the grid cells visited along the path.
//
// Return the maximum non-negative product modulo 10^9 + 7. If the maximum product is negative, return -1.
//
// Notice that the modulo is performed after getting the maximum product.
//
// Constraints:
//
// - m == grid.length
// - n == grid[i].length
// - 1 <= m, n <= 15
// - -4 <= grid[i][j] <= 4
package maximumnonnegativeproductinamatrix

const divisor = 1_000_000_007

// pair represents the maximum and minimum product up to a certain cell.
type pair [2]int

const maxProduct, minProduct = 0, 1

func maxProductPath(grid [][]int) int {
	// Approach: Use dynamic programming that keeps both the maximum and minimum path product at each cell, since a negative can flip them.
	m, n := len(grid), len(grid[0])

	// dp[i][j] = (maxProduct, minProduct) at cell (i, j)
	dp := make([][]pair, m)
	for i := range dp {
		dp[i] = make([]pair, n)
	}

	dp[0][0] = pair{grid[0][0], grid[0][0]}

	// Fill first row (can only come from the left)
	for j := 1; j < n; j++ {
		dp[0][j] = pair{dp[0][j-1][maxProduct] * grid[0][j], dp[0][j-1][minProduct] * grid[0][j]}
	}

	// Fill first column (can only come from above)
	for i := 1; i < m; i++ {
		dp[i][0] = pair{dp[i-1][0][maxProduct] * grid[i][0], dp[i-1][0][minProduct] * grid[i][0]}
	}

	for i, row := range grid[1:] {
		for j, val := range row[1:] {
			// All possible products from the top and left cells
			products := []int{
				dp[i][j+1][maxProduct] * val,
				dp[i][j+1][minProduct] * val,
				dp[i+1][j][maxProduct] * val,
				dp[i+1][j][minProduct] * val,
			}

			// Find the maximum and minimum products
			maxVal, minVal := products[0], products[0]
			for _, p := range products[1:] {
				maxVal, minVal = max(maxVal, p), min(minVal, p)
			}

			// Update the dp table
			dp[i+1][j+1] = pair{maxVal, minVal}
		}
	}

	if res := dp[m-1][n-1][maxProduct]; res >= 0 {
		return res % divisor
	}

	return -1
}
