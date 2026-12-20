// Package p4sum is LeetCode problem 18, 4Sum.
//
// Find all unique quadruplets in nums that sum to target.
//
// https://leetcode.com/problems/4sum/
//
// Given an array nums of n integers, return an array of all the unique quadruplets [nums[a], nums[b], nums[c], nums[d]] such that:
//
// - 0 <= a, b, c, d < n
// - a, b, c, and d are distinct.
// - nums[a] + nums[b] + nums[c] + nums[d] == target
//
// You may return the answer in any order.
//
// Constraints:
//
// - 1 <= nums.length <= 200
// - -10^9 <= nums[i] <= 10^9
// - -10^9 <= target <= 10^9
package p4sum

import (
	"math"
	"slices"
)

func fourSum(nums []int, target int) [][]int {
	// Approach: Sort, fix the first two numbers skipping duplicates, then close in with two pointers from both ends, skipping repeated values.
	n := len(nums)
	if n < 4 {
		return nil
	}

	// O(log(n)*n)
	slices.Sort(nums)

	res := [][]int{}

	prevA := math.MinInt
	for i, a := range nums[:n-3] {
		if a == prevA {
			continue
		}

		prevB := math.MinInt
		for j, b := range nums[i+1 : n-2] {
			if b == prevB {
				continue
			}

			// find two sum
			left, right := i+j+2, n-1
			for left < right {
				sum := a + b + nums[left] + nums[right]

				if sum == target {
					// we found a solution
					res = append(res, []int{a, b, nums[left], nums[right]})
				}

				if sum <= target {
					// increase left until we have a new number
					left++
					for left < right && nums[left-1] == nums[left] {
						left++
					}

					if sum != target {
						continue
					}
				}

				// decrease right until we have a new number
				right--
				for left < right && nums[right+1] == nums[right] {
					right--
				}
			}

			prevB = b
		}

		prevA = a
	}

	return res
}
