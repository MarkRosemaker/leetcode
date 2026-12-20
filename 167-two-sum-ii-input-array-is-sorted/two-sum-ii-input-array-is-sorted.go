// Package twosumiiinputarrayissorted is LeetCode problem 167, Two Sum II - Input Array Is Sorted.
//
// Find two numbers in a sorted array that add up to target and return their 1-indexed positions.
//
// https://leetcode.com/problems/two-sum-ii-input-array-is-sorted/
//
// You are given a 1-indexed array of integers numbers that is already sorted in non-decreasing order.
//
// Find two numbers such that they add up to a specific target number. Let these two numbers be numbers[index_1] and numbers[index_2] where 1 <= index_1 < index_2 <= numbers.length.
//
// Return the indices of the two numbers index_1 and index_2 as an integer array [index_1, index_2] of length 2.
//
// The tests are generated such that there is exactly one solution. You may not use the same element twice.
//
// Your solution must use only constant extra space.
//
// Constraints:
//
// - 2 <= numbers.length <= 3 * 10^4
// - -1000 <= numbers[i] <= 1000
// - numbers is sorted in non-decreasing order.
// - -1000 <= target <= 1000
// - The tests are generated such that there is exactly one solution.
package twosumiiinputarrayissorted

func twoSum(numbers []int, target int) []int {
	// Approach: Use two pointers from both ends, moving the left one up when the sum is too small and the right one down when too large.
	l, r := 0, len(numbers)-1
	for { // l < r: due to constraints, should always be true
		if sum := numbers[l] + numbers[r]; sum == target {
			return []int{l + 1, r + 1}
		} else if sum < target {
			l++
		} else {
			r--
		}
	}
}
