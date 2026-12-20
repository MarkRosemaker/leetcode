// Package permutations is LeetCode problem 46, Permutations.
//
// Return all permutations of an array of distinct integers.
//
// https://leetcode.com/problems/permutations/
//
// Given an array nums of distinct integers, return all the possible permutations. You can return the answer in any order.
//
// Constraints:
//
// - 1 <= nums.length <= 6
// - -10 <= nums[i] <= 10
// - All the integers of nums are unique.
package permutations

import (
	"math"
	"slices"
)

func permute(nums []int) [][]int {
	// Approach: Backtrack by marking each used number with a sentinel in place, appending the last remaining number to finish a permutation.
	return permute2(nums, nil, nil)
}

func isAvailable(n int) bool { return n != math.MinInt }

func permute2(nums []int, res [][]int, perm []int) [][]int {
	// check if we are almost done
	if len(perm) == len(nums)-1 {
		// just add the last remaining element
		return append(res, append(perm, nums[slices.IndexFunc(nums, isAvailable)]))
	}

	for i, n := range nums {
		if n != math.MinInt {
			// mark the number as not available while we backtrack
			nums[i] = math.MinInt

			// recursively call permute2 with updated result and larger permutation size
			res = permute2(nums, res, append(perm, n))

			// mark the number as available again
			nums[i] = n
		}
	}

	return res
}
