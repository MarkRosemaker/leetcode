// Package rotatearray is LeetCode problem 189, Rotate Array.
//
// Rotate an array to the right by k steps.
//
// https://leetcode.com/problems/rotate-array/
//
// Given an integer array nums, rotate the array to the right by k steps, where k is non-negative.
//
// Constraints:
//
// - 1 <= nums.length <= 10^5
// - -2^31 <= nums[i] <= 2^31 - 1
// - 0 <= k <= 10^5
//
// Follow up:
//
// - Try to come up with as many solutions as you can. There are at least three different ways to solve this problem.
// - Could you do it in-place with O(1) extra space?
package rotatearray

import "slices"

func rotate(nums []int, k int) {
	// Approach: Reverse the whole array, then reverse the first k and the remaining elements separately.
	k %= len(nums) // simplify rotations
	if k == 0 {
		return // early exit if not rotated
	}

	// Solution 1: clean but using extra space
	// for i, num := range slices.Clone(nums) {
	// 	nums[(i+k)%len(nums)] = num
	// }

	// Solution 2: in place, no extra space but O(nk) complexity
	// for range k {
	// 	prev := nums[len(nums)-1]
	// 	for i, num := range nums {
	// 		nums[i] = prev
	// 		= num
	// 	}
	// }

	// Solution 3: three reversions with O(n+k) complexity, O(1) space
	slices.Reverse(nums)     // the whole array, e.g. [7 6 5 4 3 2 1]
	slices.Reverse(nums[:k]) // the first k elements, e.g. [5 6 7 4 3 2 1]
	slices.Reverse(nums[k:]) // the rest, e.g. [5 6 7 1 2 3 4]
}
