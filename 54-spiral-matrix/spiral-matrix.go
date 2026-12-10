// Package spiralmatrix is LeetCode problem 54, Spiral Matrix.
//
// Return all elements of the matrix in spiral order.
//
// https://leetcode.com/problems/spiral-matrix/
//
// Given an m x n matrix, return all elements of the matrix in spiral order.
//
// Constraints:
//
// - m == matrix.length
// - n == matrix[i].length
// - 1 <= m, n <= 10
// - -100 <= matrix[i][j] <= 100
package spiralmatrix

func spiralOrder(matrix [][]int) []int {
	// Approach: Traverse the matrix in spiral order by adjusting boundaries and copying elements.
	m := len(matrix)
	n := len(matrix[0])
	mn := m * n

	res := make([]int, mn)

	var i, top, left int

	right := n - 1
	bottom := m - 1
	for {
		// go from left to right on the top line
		copy(res[i:], matrix[top][left:right+1])
		i += right - left + 1

		if i == mn {
			return res // m is odd
		}

		top++ // we're done with the top line

		// go down on the right until before the bottom line
		for row := top; row < bottom; row++ {
			res[i] = matrix[row][right]
			i++
		}

		// go from right to left on the bottom line
		for col := right; left <= col; col-- {
			res[i] = matrix[bottom][col]
			i++
		}

		if i == mn {
			return res // m is even
		}

		right--  // we're done with the right column
		bottom-- // we're done with the bottom column

		// go up until before the first line
		for row := bottom; top <= row; row-- {
			res[i] = matrix[row][left]
			i++
		}

		left++ // we are done with the left part
	}
}
