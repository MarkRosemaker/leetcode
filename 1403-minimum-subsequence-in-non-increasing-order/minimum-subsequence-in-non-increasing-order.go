// Package minimumsubsequenceinnonincreasingorder is LeetCode problem 1403, Minimum Subsequence in Non-Increasing Order.
//
// Return the smallest subsequence, in non-increasing order, whose sum exceeds the sum of the rest.
//
// https://leetcode.com/problems/minimum-subsequence-in-non-increasing-order/
//
// Given the array nums, obtain a subsequence of the array whose sum of elements is strictly greater than the sum of the non included elements in such subsequence.
//
// If there are multiple solutions, return the subsequence with minimum size and if there still exist multiple solutions, return the subsequence with the maximum total sum of all its elements. A subsequence of an array can be obtained by erasing some (possibly zero) elements from the array.
//
// Note that the solution with the given constraints is guaranteed to be unique. Also return the answer sorted in non-increasing order.
//
// Constraints:
//
// - 1 <= nums.length <= 500
// - 1 <= nums[i] <= 100
package minimumsubsequenceinnonincreasingorder

import (
	"slices"
)

func minSubsequence(nums []int) []int {
	// Approach: Sort in descending order and take the shortest prefix whose sum exceeds half the total.
	// Reverse sorting ensures the subsequence has minimum size and maximum total sum
	slices.SortFunc(nums, func(a, b int) int { return b - a })

	totalSum := 0
	for _, num := range nums {
		totalSum += num
	}

	// The sum of subsequence should be larger than half the total sum
	wantSum := totalSum / 2

	subSeqSum := 0
	for i, num := range nums {
		if subSeqSum += num; subSeqSum > wantSum {
			return nums[:i+1]
		}
	}

	// NOTE: Due to the constraints, this part is unreachable.
	return nums
}
