// Package setmatrixzeroes is LeetCode problem 73, Set Matrix Zeroes.
//
// Set entire rows and columns to zero if an element is zero, in place.
//
// https://leetcode.com/problems/set-matrix-zeroes/
//
// Given an m x n integer matrix `matrix`, if an element is 0, set its entire row and column to 0's.
//
// You must do it in place (https://en.wikipedia.org/wiki/In-place_algorithm).
//
// Constraints:
//
// - m == matrix.length
// - n == matrix[0].length
// - 1 <= m, n <= 200
// - -2^31 <= matrix[i][j] <= 2^31 - 1
//
// Follow up:
//
// - A straightforward solution using O(mn) space is probably a bad idea.
// - A simple improvement uses O(m + n) space, but still not the best solution.
// - Could you devise a constant space solution?
package setmatrixzeroes

import "slices"

func setZeroes(matrix [][]int) {
	// Approach: Use last row and column as markers to avoid extra space.
	m := len(matrix)
	n := len(matrix[0])

	// before using last row and column as markers,
	// record weather they had a zero in the beginning
	if slices.Contains(matrix[m-1], 0) {
		defer func() {
			for col := range n {
				matrix[m-1][col] = 0
			}
		}()
	}

	// set the last column to zero if needed
	for row := range m {
		if matrix[row][n-1] == 0 {
			defer func() {
				for row := range m {
					matrix[row][n-1] = 0
				}
			}()

			break
		}
	}

	// Use last row and colum as markers
	for row := range m - 1 {
		for col := range n - 1 {
			if matrix[row][col] == 0 {
				matrix[m-1][col] = 0
				matrix[row][n-1] = 0
			}
		}
	}

	// Set the marked rows and columns to zero
	for row := range m - 1 {
		for col := range n - 1 {
			if matrix[m-1][col] == 0 || matrix[row][n-1] == 0 {
				matrix[row][col] = 0
			}
		}
	}
}
