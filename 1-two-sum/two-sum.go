// Package twosum is LeetCode problem 1, Two Sum.
//
// Find two distinct indices in nums such that their sum is target.
//
// https://leetcode.com/problems/two-sum/
//
// You are given an array of integers nums and an integer target, return indices of the two numbers such that they add up to target.
//
// You may assume that each input would have exactly one solution, and you may not use the same element twice.
//
// You can return the answer in any order.
//
// Constraints:
//
// - 2 <= nums.length <= 10^4
// - -10^9 <= nums[i] <= 10^9
// - -10^9 <= target <= 10^9
// - Only one valid answer exists.
//
// Follow-up: Can you come up with an algorithm that is less than O(n^2) time complexity?
package twosum

func twoSum(nums []int, target int) []int {
	// Approach: Hash map. Iterate and check if current value exists. If yes, return indices; otherwise, store.
	// we record already in the first iteration which other number we would need
	// and what their index is
	need := map[int]int{}
	for j, n := range nums {
		if i, ok := need[n]; ok {
			return []int{i, j}
		}

		need[target-n] = j
	}

	panic("no valid answer found")
}
