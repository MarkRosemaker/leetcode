// Package triangle is LeetCode problem 120, Triangle.
//
// Return the minimum path sum from the top to the bottom of a triangle.
//
// https://leetcode.com/problems/triangle/
//
// Given a triangle array, return the minimum path sum from top to bottom.
//
// For each step, you may move to an adjacent number of the row below. More formally, if you are on index i on the current row, you may move to either index i or index i + 1 on the next row.
//
// Constraints:
//
// - 1 <= triangle.length <= 200
// - triangle[0].length == 1
// - triangle[i].length == triangle[i - 1].length + 1
// - -10^4 <= triangle[i][j] <= 10^4
//
// Follow up: Could you do this using only O(n) extra space, where n is the total number of rows in the triangle?
package triangle

import "slices"

func minimumTotal(triangle [][]int) int {
	// Approach: Use bottom-up DP in place, adding to each cell the smaller of its two children in the row below.
	// Greedy approach: start at the bottom and store on the next row up

	// The last row is done, start at the second to last row and work our way up
	for r, row := range slices.Backward(triangle[:len(triangle)-1]) {
		for c := range row {
			// We figure out the min path sum for this node by looking at the next row
			triangle[r][c] += min(triangle[r+1][c], triangle[r+1][c+1])
		}

		triangle[r+1] = nil // free up memory
	}

	// Top of the triangle is now the min path sum
	return triangle[0][0]
}
