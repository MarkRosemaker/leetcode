// Package p3sumclosest is LeetCode problem 16, 3Sum Closest.
//
// Find the sum of three integers in nums that is closest to target.
//
// https://leetcode.com/problems/3sum-closest/
//
// You are given an integer array nums of length n and an integer target.
//
// Find three integers at distinct indices in nums such that the sum is closest to target.
//
// Return the sum of the three integers.
//
// You may assume that each input would have exactly one solution.
//
// Constraints:
//
// - 3 <= nums.length <= 500
// - -1000 <= nums[i] <= 1000
// - -10^4 <= target <= 10^4
package p3sumclosest

import (
	"slices"
)

func threeSumClosest(nums []int, target int) int {
	// Approach: Sort, then for each first element move two pointers inward from both ends, tracking the sum closest to the target.
	// O(log(n)*n)
	slices.Sort(nums)

	// start with the three lowest numbers
	sumClosest := nums[0] + nums[1] + nums[2]
	diffBest := diff(target, sumClosest)

	// O(n^2) - ranging over almost all numbers, closing in left and right
	for i := range len(nums) - 2 {
		// start with the next one and the last
		left, right := i+1, len(nums)-1

		for left < right {
			sum := nums[i] + nums[left] + nums[right]
			diff := diff(target, sum)

			if diff == 0 {
				return sum
			}

			if diff < diffBest {
				diffBest = diff
				sumClosest = sum
			}

			if sum < target {
				left++
			} else {
				right--
			}
		}
	}

	return sumClosest
}

func diff(a, b int) int {
	if a < b {
		return b - a
	}

	return a - b
}
