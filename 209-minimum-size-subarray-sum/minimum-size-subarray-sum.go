// Package minimumsizesubarraysum is LeetCode problem 209, Minimum Size Subarray Sum.
//
// Return the minimal length of a subarray whose sum is at least target, or 0.
//
// https://leetcode.com/problems/minimum-size-subarray-sum/
//
// Given an array of positive integers nums and a positive integer target, return the minimal length of a subarray whose sum is greater than or equal to target. If there is no such subarray, return 0 instead.
//
// Constraints:
//
// - 1 <= target <= 10^9
// - 1 <= nums.length <= 10^5
// - 1 <= nums[i] <= 10^4
//
// Follow up: If you have figured out the O(n) solution, try coding another solution of which the time complexity is O(n log(n)).
package minimumsizesubarraysum

import "math"

func minSubArrayLen(target int, nums []int) int {
	// Approach: Use a sliding window, growing it to the right and shrinking it from the left while the sum reaches the target.
	minLen := math.MaxInt

	l := -1
	sum := 0
	for r, num := range nums {
		// expand window to the right
		sum += num

		// contract window from the left until sum < target
		for target <= sum {
			minLen = min(minLen, r-l)
			l++
			sum -= nums[l]
		}
	}

	if minLen == math.MaxInt {
		return 0
	}

	return minLen
}
