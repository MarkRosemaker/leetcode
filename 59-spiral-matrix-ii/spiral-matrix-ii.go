// Package spiralmatrixii is LeetCode problem 59, Spiral Matrix II.
//
// Generate an n x n matrix filled with 1 to n^2 in spiral order.
//
// https://leetcode.com/problems/spiral-matrix-ii/
//
// Given a positive integer n, generate an n x n matrix filled with elements from 1 to n^2 in spiral order.
//
// Constraints:
//
// - 1 <= n <= 20
package spiralmatrixii

func generateMatrix(n int) [][]int {
	// Approach: Fill the matrix layer by layer in a spiral, shrinking the top, right, bottom and left bounds after each side.
	// Initialize the matrix
	m := make([][]int, n)
	for r := range n {
		m[r] = make([]int, n)
	}

	v := 1
	left, top, right, bottom := 0, 0, n, n
	for {
		// Go from left to right at the top
		for c := left; c < right; c++ {
			m[top][c] = v
			v++
		}

		right--
		top++

		if left > right {
			return m
		}

		// Go down on the right
		for r := top; r < bottom; r++ {
			m[r][right] = v
			v++
		}

		bottom--

		// Go left at the bottom
		for c := right - 1; c >= left; c-- {
			m[bottom][c] = v
			v++
		}

		// Go up on the left
		for r := bottom - 1; r >= top; r-- {
			m[r][left] = v
			v++
		}

		left++
	}
}
