// Package longestsubsequencewithdecreasingadjacentdifference is LeetCode problem 3409, Longest Subsequence With Decreasing Adjacent Difference.
//
// Return the length of the longest subsequence whose absolute adjacent differences are non-increasing.
//
// https://leetcode.com/problems/longest-subsequence-with-decreasing-adjacent-difference/
//
// You are given an array of integers nums.
//
// Your task is to find the length of the longest subsequence seq of nums, such that the absolute differences between consecutive elements form a non-increasing sequence of integers. In other words, for a subsequence seq_0, seq_1, seq_2, ..., seq_m of nums, |seq_1 - seq_0| >= |seq_2 - seq_1| >= ... >= |seq_m - seq_(m - 1)|.
//
// Return the length of such a subsequence.
//
// Constraints:
//
// - 2 <= nums.length <= 10^4
// - 1 <= nums[i] <= 300
package longestsubsequencewithdecreasingadjacentdifference

const maxNum = 300 // equal to maximum possible difference +1

func longestSubsequence(nums []int) int {
	// Approach: Use DP over the last value and last difference, scanning differences from largest to smallest to carry the best length.
	// 2D DP array dp[num][diff]:
	// dp[num][diff] represents the longest subsequence ending at num with an adjacent difference of diff.
	dp := [maxNum + 1][maxNum]int{}
	res := 0

	for _, num := range nums {
		mx := 0

		for d := maxNum - 1; 0 <= d; d-- {
			left, right := num-d, num+d
			if 0 > left && right > maxNum {
				continue // no update possible
			}

			if 0 <= left && mx < dp[left][d]+1 {
				mx = dp[left][d] + 1
			}

			if right <= maxNum && mx < dp[right][d]+1 {
				mx = dp[right][d] + 1
			}

			dp[num][d] = mx
		}

		if res < mx {
			res = mx
		}
	}

	return res
}
