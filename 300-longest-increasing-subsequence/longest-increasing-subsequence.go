// Package longestincreasingsubsequence is LeetCode problem 300, Longest Increasing Subsequence.
//
// Find the length of the longest strictly increasing subsequence.
//
// https://leetcode.com/problems/longest-increasing-subsequence/
//
// Given an integer array nums, return the length of the longest strictly increasing subsequence.
//
// Constraints:
//
// - 1 <= nums.length <= 2500
// - -10^4 <= nums[i] <= 10^4
//
// Follow up: Can you come up with an algorithm that runs in O(n log(n)) time complexity?
package longestincreasingsubsequence

func lengthOfLIS(nums []int) int {
	// Approach: Use binary search to determine the position to replace or extend the subsequence.
	var sub []int

	for _, num := range nums {
		// use two pointer to find where num can fit in the sequence
		l, r := 0, len(sub)
		for l < r {
			m := (l + r) / 2
			if sub[m] < num {
				l = m + 1
			} else {
				r = m
			}
		}

		if l < len(sub) {
			// improve the subsequence by replacing the value at l
			// the subsequence retains its property because the algorithm above ensures:
			// sub[l-1] < num <= sub[l] < sub[l+1]
			sub[l] = num
		} else {
			// expand the subsequence, we know sub[len(sub)-1] < num
			sub = append(sub, num)
		}
	}

	return len(sub)
}
