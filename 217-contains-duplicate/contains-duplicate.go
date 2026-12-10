// Package containsduplicate is LeetCode problem 217, Contains Duplicate.
//
// Return true if any value appears at least twice in the array, and false if every element is distinct.
//
// https://leetcode.com/problems/contains-duplicate/
//
// Given an integer array nums, return true if any value appears at least twice in the array, and return false if every element is distinct.
//
// Constraints:
//
// - 1 <= nums.length <= 10^5
// - -10^9 <= nums[i] <= 10^9
package containsduplicate

func containsDuplicate(nums []int) bool {
	// Approach: Use a hash map to track unique elements and check for duplicates.
	uniq := map[int]struct{}{}

	for _, num := range nums {
		if _, ok := uniq[num]; ok {
			return true
		}

		uniq[num] = struct{}{}
	}

	return false
}
