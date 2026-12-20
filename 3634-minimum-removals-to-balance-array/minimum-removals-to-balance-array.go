// Package minimumremovalstobalancearray is LeetCode problem 3634, Minimum Removals to Balance Array.
//
// Return the minimum number of removals to make an array's maximum at most k times its minimum.
//
// https://leetcode.com/problems/minimum-removals-to-balance-array/
//
// You are given an integer array nums and an integer k.
//
// An array is considered balanced if the value of its maximum element is at most k times the minimum element.
//
// You may remove any number of elements from nums without making it empty.
//
// Return the minimum number of elements to remove so that the remaining array is balanced.
//
// Note: An array of size 1 is considered balanced as its maximum and minimum are equal, and the condition always holds true.
//
// Constraints:
//
// - 1 <= nums.length <= 10^5
// - 1 <= nums[i] <= 10^9
// - 1 <= k <= 10^5
package minimumremovalstobalancearray

import (
	"slices"
)

func minRemoval(nums []int, k int) int {
	// Approach: Sort the array and slide a window whose maximum is at most k times its minimum, removing everything outside the longest one.
	slices.Sort(nums) // Sort the array to make windowing easier

	n := len(nums)
	maxWindowLen := 0 // Track the size of the largest balanced subarray

	l := 0                     // Left pointer of the window
	for r, num := range nums { // r is the right pointer
		// Shrink the window from the left so that nums[l:r+1] remains balanced
		// The window is balanced if nums[r] <= k * nums[l]
		for l <= r && nums[l]*k < num {
			l++ // Move left pointer to maintain balance
		}

		// Update the maximum window length found so far
		maxWindowLen = max(maxWindowLen, r-l+1)

		// Early exit: if the remaining elements can't form a larger window
		if maxWindowLen > n-l {
			break
		}
	}

	// Minimum removals = total elements - size of largest balanced subarray
	return n - maxWindowLen
}
