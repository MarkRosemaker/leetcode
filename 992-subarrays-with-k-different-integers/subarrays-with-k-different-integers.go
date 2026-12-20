// Package subarrayswithkdifferentintegers is LeetCode problem 992, Subarrays with K Different Integers.
//
// Return the number of subarrays with exactly k different integers.
//
// https://leetcode.com/problems/subarrays-with-k-different-integers/
//
// Given an integer array nums and an integer k, return the number of good subarrays of nums.
//
// A good array is an array where the number of different integers in that array is exactly k.
//
// - For example, [1,2,3,1,2] has 3 different integers: 1, 2, and 3.
//
// A subarray is a contiguous part of an array.
//
// Constraints:
//
// - 1 <= nums.length <= 2 * 10^4
// - 1 <= nums[i], k <= nums.length
package subarrayswithkdifferentintegers

func subarraysWithKDistinct(nums []int, k int) int {
	// Approach: Count subarrays with at most k distinct values minus those with at most k-1, each with a sliding window over value counts.
	return countAtMostKDistinct(nums, k) - countAtMostKDistinct(nums, k-1)
}

// countAtMostKDistinct returns the number of subarrays with at most k distinct integers.
func countAtMostKDistinct(nums []int, k int) int {
	n := len(nums)

	// res accumulates the number of subarrays with at most k distinct integers
	res := 0
	// count keeps track of the frequency of each integer in the current window.
	// It is sized n+1 because nums[i] can be up to n, and we use 1-based indexing for convenience.
	count := make([]int, n+1)
	// unique keeps track of the number of distinct integers in the current window
	unique := 0

	l := 0
	for r, num := range nums {
		// Expand the window to the right
		count[num]++

		// If we haven't seen this number before, we gained a distinct number
		if count[num] == 1 {
			unique++
		}

		// Shrink the window until the subarray is good
		for ; unique > k; l++ {
			count[nums[l]]--

			if count[nums[l]] == 0 {
				unique--
			}
		}

		// Add the number of valid subarrays ending at index r (all subarrays starting from l to r)
		res += r - l + 1
	}

	return res
}
