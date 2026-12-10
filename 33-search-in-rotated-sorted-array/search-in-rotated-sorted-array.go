// Package searchinrotatedsortedarray is LeetCode problem 33, Search in Rotated Sorted Array.
//
// Search for a target value in a rotated sorted array.
//
// https://leetcode.com/problems/search-in-rotated-sorted-array/
//
// There is an integer array nums sorted in ascending order (with distinct values).
//
// Prior to being passed to your function, nums is possibly left rotated at an unknown index k (1 <= k < nums.length) such that the resulting array is [nums[k], nums[k+1], ..., nums[n-1], nums[0], nums[1], ..., nums[k-1]] (0-indexed). For example, [0,1,2,4,5,6,7] might be left rotated by 3 indices and become [4,5,6,7,0,1,2].
//
// Given the array nums after the possible rotation and an integer target, return the index of target if it is in nums, or -1 if it is not in nums.
//
// You must write an algorithm with O(log n) runtime complexity.
//
// Constraints:
//
// - 1 <= nums.length <= 5000
// - -10^4 <= nums[i] <= 10^4
// - All values of nums are unique.
// - nums is an ascending array that is possibly rotated.
// - -10^4 <= target <= 10^4
package searchinrotatedsortedarray

func search(nums []int, target int) int {
	// Approach: Binary search. Determine which half is ordered and search within it.
	l, r := 0, len(nums)-1
	for l < r {
		mid := (l + r) / 2

		if nums[mid] <= nums[r] { // rotation point is before mid
			if nums[mid] <= target && target <= nums[r] {
				// target is on the right side
				return searchOrdered(nums, target, mid, r)
			}

			r = mid // target is on the left side

			continue
		}

		// rotation point is after mid
		if nums[l] <= target && target <= nums[mid] {
			// target is on the left side
			return searchOrdered(nums, target, l, mid)
		}

		l = mid + 1 // continue with right half
	}

	if nums[l] == target {
		return l
	}

	return -1
}

func searchOrdered(nums []int, target, l, r int) int {
	for l < r {
		if mid := (l + r) / 2; nums[mid] < target {
			l = mid + 1
		} else {
			r = mid
		}
	}

	if nums[l] == target {
		return l
	}

	return -1
}
