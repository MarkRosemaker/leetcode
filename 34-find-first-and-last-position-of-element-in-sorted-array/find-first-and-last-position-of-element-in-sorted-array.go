// Package findfirstandlastpositionofelementinsortedarray is LeetCode problem 34, Find First and Last Position of Element in Sorted Array.
//
// Find the first and last position of target in a sorted array in O(log n) time.
//
// https://leetcode.com/problems/find-first-and-last-position-of-element-in-sorted-array/
//
// Given an array of integers nums sorted in non-decreasing order, find the starting and ending position of a given target value.
//
// If target is not found in the array, return [-1, -1].
//
// You must write an algorithm with O(log n) runtime complexity.
//
// Constraints:
//
// - 0 <= nums.length <= 10^5
// - -10^9 <= nums[i] <= 10^9
// - nums is a non-decreasing array.
// - -10^9 <= target <= 10^9
package findfirstandlastpositionofelementinsortedarray

func searchRange(nums []int, target int) []int {
	// Approach: Use two binary searches, one for the leftmost and one for the rightmost index of the target.
	// Check if the array is empty
	// If it is, return [-1, -1]
	if len(nums) == 0 {
		return []int{-1, -1}
	}

	// Use binary search to find the leftmost index of the target
	// If the leftmost index is found, use it to find the rightmost index
	if l := binarySearchLeft(nums, target); l != -1 {
		return []int{l, binarySearchRight(nums, target)}
	}

	return []int{-1, -1}
}

func binarySearchLeft(nums []int, target int) int {
	// Perform binary search to find the leftmost index of the target
	l, r := 0, len(nums)-1
	for l < r {
		if mid := (l + r) / 2; nums[mid] == target {
			r = mid
		} else if nums[mid] < target {
			l = mid + 1
		} else {
			r = mid - 1
		}
	}

	// Check if the leftmost index was found
	if nums[l] == target {
		return l
	}

	return -1
}

func binarySearchRight(nums []int, target int) int {
	l, r := 0, len(nums)-1
	for l < r {
		if mid := (l + r) / 2; nums[mid] == target {
			l = mid
			if l+1 == r {
				if nums[r] != target {
					return l
				}

				l = r
			}
		} else if nums[mid] < target {
			l = mid + 1
		} else {
			r = mid - 1
		}
	}

	// Note: Since we found the leftmost index, we always find the rightmost index
	// No need to check if nums[l] == target here
	return l
}
