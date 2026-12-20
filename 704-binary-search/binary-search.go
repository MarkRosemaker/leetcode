// Package binarysearch is LeetCode problem 704, Binary Search.
//
// Return the index of target in a sorted array, or -1, in O(log n) time.
//
// https://leetcode.com/problems/binary-search/
//
// Given an array of integers nums which is sorted in ascending order, and an integer target, write a function to search target in nums. If target exists, then return its index. Otherwise, return -1.
//
// You must write an algorithm with O(log n) runtime complexity.
//
// Constraints:
//
// - 1 <= nums.length <= 10^4
// - -10^4 < nums[i], target < 10^4
// - All the integers in nums are unique.
// - nums is sorted in ascending order.
package binarysearch

func search(nums []int, target int) int {
	// Approach: Use binary search, halving the range by comparing the middle element with the target.
	l, r := 0, len(nums)-1
	for l <= r {
		switch mid := (l + r) / 2; {
		case nums[mid] == target: // target found, return index
			return mid
		case nums[mid] < target: // search right half
			l = mid + 1
		default: // i.e. nums[mid] > target, search left half
			r = mid - 1
		}
	}

	return -1
}
