// Package nextpermutation is LeetCode problem 31, Next Permutation.
//
// Rearrange an array into its next lexicographically greater permutation in place.
//
// https://leetcode.com/problems/next-permutation/
//
// A permutation of an array of integers is an arrangement of its members into a sequence or linear order.
//
// - For example, for arr = [1, 2, 3], the following are all the permutations of arr: [1, 2, 3], [1, 3, 2], [2, 1, 3], [2, 3, 1], [3, 1, 2], [3, 2, 1].
//
// The next permutation of an array of integers is the next lexicographically greater permutation of its integer. More formally, if all the permutations of the array are sorted in one container according to their lexicographical order, then the next permutation of that array is the permutation that follows it in the sorted container. If such arrangement is not possible, the array must be rearranged as the lowest possible order (i.e., sorted in ascending order).
//
// Examples:
//
// - The next permutation of arr = [1, 2, 3] is [1, 3, 2].
// - The next permutation of arr = [2, 3, 1] is [3, 1, 2].
// - The next permutation of arr = [3, 2, 1] is [1, 2, 3] because [3, 2, 1] does not have a lexicographical larger rearrangement.
//
// Given an array of integers nums, find the next permutation of nums.
//
// The replacement must be in place (http://en.wikipedia.org/wiki/In-place_algorithm) and use only constant extra memory.
//
// Constraints:
//
// - 1 <= nums.length <= 100
// - 0 <= nums[i] <= 100
package nextpermutation

import (
	"math"
	"slices"
)

func nextPermutation(nums []int) {
	// Approach: Find the rightmost ascent, reverse the suffix after it, and swap the pivot with the smallest larger value in that suffix.
	// Traverse from the end to find the first pair where nums[i-1] < nums[i]
	i := len(nums) - 1
	for i > 0 && nums[i-1] >= nums[i] {
		i--
	}

	if i == 0 {
		// Last permutation, reverse to get the first one
		slices.Reverse(nums)
		return
	}

	// Reverse the suffix starting at i to get the next permutation base
	slices.Reverse(nums[i:])

	// Find the smallest number in the suffix greater than nums[i-1]
	newVal := math.MaxInt
	newValIdx := -1
	for idx, num := range nums[i:] {
		if nums[i-1] < num && num < newVal {
			newVal = num
			newValIdx = idx
		}
	}

	// Swap nums[i-1] with the found number
	nums[i-1], nums[i+newValIdx] = nums[i+newValIdx], nums[i-1]
}
