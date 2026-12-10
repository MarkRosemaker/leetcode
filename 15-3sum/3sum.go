// Package p3sum is LeetCode problem 15, 3Sum.
//
// Find all unique triplets in nums that sum to zero.
//
// https://leetcode.com/problems/3sum/
//
// Given an integer array nums, return all the triplets [nums[i], nums[j], nums[k]] such that i != j, i != k, and j != k, and nums[i] + nums[j] + nums[k] == 0.
//
// Notice that the solution set must not contain duplicate triplets.
//
// Constraints:
//
// - 3 <= nums.length <= 3000
// - -10^5 <= nums[i] <= 10^5
package p3sum

import "slices"

func threeSum(nums []int) [][]int {
	// Approach: Sort array. Use two pointers to find triplets. Skip duplicates.
	// sort the numbers in order to be able to use two pointers
	slices.Sort(nums)

	var res [][]int
	for i, n := range nums[:len(nums)-2] {
		if i > 0 && n == nums[i-1] {
			continue // skip duplicates
		}

		// two pointers
		l, r := i+1, len(nums)-1

		for l < r {
			sum := n + nums[l] + nums[r]
			switch {
			case sum < 0:
				l++ // move the left pointer to increase the sum
			case sum > 0:
				r-- // move the right pointer to decrease the sum
			default:
				// found a solution, add it to the result
				res = append(res, []int{n, nums[l], nums[r]})

				// narrow both pointers
				l++
				r--

				// skip duplicates the left pointer encounters
				for l < r && nums[l] == nums[l-1] {
					l++
				}

				// skip duplicates the right pointer encounters
				for l < r && nums[r] == nums[r+1] {
					r--
				}
			}
		}
	}

	return res
}
