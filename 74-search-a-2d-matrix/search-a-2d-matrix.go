// Package searcha2dmatrix is LeetCode problem 74, Search a 2D Matrix.
//
// Determine if target is in a matrix that is sorted row by row.
//
// https://leetcode.com/problems/search-a-2d-matrix/
//
// You are given an m x n integer matrix `matrix` with the following two properties:
//
// - Each row is sorted in non-decreasing order.
// - The first integer of each row is greater than the last integer of the previous row.
//
// Given an integer target, return true if target is in matrix or false otherwise.
//
// You must write a solution in O(log(m * n)) time complexity.
//
// Constraints:
//
// - m == matrix.length
// - n == matrix[i].length
// - 1 <= m, n <= 100
// - -10^4 <= matrix[i][j], target <= 10^4
package searcha2dmatrix

func searchMatrix(matrix [][]int, target int) bool {
	// Approach: Binary search over the matrix as one flattened sorted array, mapping each index to a row and column.
	m, n := len(matrix), len(matrix[0])

	for l, r := 0, m*n; l < r; {
		mid := (l + r) / 2
		if cell := matrix[mid/n][mid%n]; target > cell {
			// continue with the right part
			l = mid + 1
		} else if target < cell {
			// continue with the left part
			r = mid
		} else {
			return true
		}
	}

	return false
}
