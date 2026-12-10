// Package rotateimage is LeetCode problem 48, Rotate Image.
//
// Rotate an n x n 2D matrix by 90 degrees clockwise in-place.
//
// https://leetcode.com/problems/rotate-image/
//
// You are given an n x n 2D matrix representing an image, rotate the image by 90 degrees (clockwise).
//
// You have to rotate the image in-place (https://en.wikipedia.org/wiki/In-place_algorithm), which means you have to modify the input 2D matrix directly. DO NOT allocate another 2D matrix and do the rotation.
//
// Constraints:
//
// - n == matrix.length == matrix[i].length
// - 1 <= n <= 20
// - -1000 <= matrix[i][j] <= 1000
package rotateimage

func rotate(matrix [][]int) {
	// Approach: Rotate layers of the matrix starting from the outermost layer.
	n := len(matrix)

	// loop in a way that we are not rotating the same elements multiple times,
	// i.e. range over a quarter of the matrix that doesn't overlap when rotated
	for i := range n / 2 {
		for j, stop := i, n-i-1; j < stop; j++ {
			// rotate 4 times
			matrix[j][n-i-1], matrix[n-i-1][n-j-1], matrix[n-j-1][i], matrix[i][j] = matrix[i][j], matrix[j][n-i-1], matrix[n-i-1][n-j-1], matrix[n-j-1][i]
		}
	}
}
