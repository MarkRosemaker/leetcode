// Package searchinsertposition is LeetCode problem 35, Search Insert Position.
//
// Return the index of target in a sorted array, or where it would be inserted.
//
// https://leetcode.com/problems/search-insert-position/
//
// Given a sorted array of distinct integers and a target value, return the index if the target is found. If not, return the index where it would be if it were inserted in order.
//
// You must write an algorithm with O(log n) runtime complexity.
//
// Constraints:
//
// - 1 <= nums.length <= 10^4
// - -10^4 <= nums[i] <= 10^4
// - nums contains distinct values sorted in ascending order.
// - -10^4 <= target <= 10^4
package searchinsertposition

func searchInsert(nums []int, target int) int {
	// Approach: Use binary search, returning the target's index or the left bound where it would be inserted.
	l, r := 0, len(nums)-1
	for l <= r {
		if mid := l + (r-l)/2; nums[mid] < target {
			l = mid + 1
		} else if nums[mid] > target {
			r = mid - 1
		} else {
			return mid
		}
	}

	return l
}
