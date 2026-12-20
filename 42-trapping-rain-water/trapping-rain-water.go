// Package trappingrainwater is LeetCode problem 42, Trapping Rain Water.
//
// Compute how much rain water an elevation map can trap.
//
// https://leetcode.com/problems/trapping-rain-water/
//
// Given n non-negative integers representing an elevation map where the width of each bar is 1, compute how much water it can trap after raining.
//
// Constraints:
//
// - n == height.length
// - 1 <= n <= 2 * 10^4
// - 0 <= height[i] <= 10^5
package trappingrainwater

func trap(height []int) int {
	// Approach: Use two pointers from both ends, advancing the side with the lower maximum and adding water below that maximum.
	l, r := 0, len(height)-1
	water := 0
	leftMax, rightMax := height[l], height[r]

	for l < r {
		if leftMax < rightMax {
			// If the left boundary is lower, process from the left.
			l++

			if height[l] < leftMax {
				// Current bar is lower than the left boundary, trap water.
				water += leftMax - height[l]
			} else {
				// Current bar is higher, update left boundary.
				leftMax = height[l]
			}
		} else {
			// If the right boundary is lower or equal, process from the right.
			r--

			if height[r] < rightMax {
				// Current bar is lower than the right boundary, trap water.
				water += rightMax - height[r]
			} else {
				// Current bar is higher, update right boundary.
				rightMax = height[r]
			}
		}
	}

	return water
}
