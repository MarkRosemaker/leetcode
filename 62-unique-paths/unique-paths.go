// Package uniquepaths is LeetCode problem 62, Unique Paths.
//
// Return the number of unique paths for a robot to move from the top-left to the bottom-right corner of an m x n grid.
//
// https://leetcode.com/problems/unique-paths/
//
// There is a robot on an m x n grid. The robot is initially located at the top-left corner (i.e., grid[0][0]). The robot tries to move to the bottom-right corner (i.e., grid[m - 1][n - 1]). The robot can only move either down or right at any point in time.
//
// Given the two integers m and n, return the number of possible unique paths that the robot can take to reach the bottom-right corner.
//
// The test cases are generated so that the answer will be less than or equal to 2 * 10^9.
//
// Constraints:
//
// - 1 <= m, n <= 100
package uniquepaths

import "math/big"

func uniquePaths(m, n int) int {
	// Approach: Use combinatorial approach to calculate the number of unique paths.
	return int((&big.Int{}).Binomial(int64(m+n-2), int64(m-1)).Uint64())
}
