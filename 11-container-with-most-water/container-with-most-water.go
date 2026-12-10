// Package containerwithmostwater is LeetCode problem 11, Container With Most Water.
//
// Find two lines in height that form a container with the most water.
//
// https://leetcode.com/problems/container-with-most-water/
//
// You are given an integer array height of length n. There are n vertical lines drawn such that the two endpoints of the i^th line are (i, 0) and (i, height[i]).
//
// Find two lines that together with the x-axis form a container, such that the container contains the most water.
//
// Return the maximum amount of water a container can store.
//
// Notice that you may not slant the container.
//
// Constraints:
//
// - n == height.length
// - 2 <= n <= 10^5
// - 0 <= height[i] <= 10^4
package containerwithmostwater

func maxArea(height []int) int {
	// Approach: Two-pointer approach. Move pointers inward, calculate area, and keep the larger height.
	area := 0

	// O(n) - we narrow down the width each step
	for l, r := 0, len(height)-1; l < r; {
		area = max(area, min(height[l], height[r])*(r-l))

		// keep the larger height for the next iteration
		if height[l] < height[r] {
			l++
		} else {
			r--
		}
	}

	return area
}
