// Package subsets is LeetCode problem 78, Subsets.
//
// Return all subsets of an array of unique elements.
//
// https://leetcode.com/problems/subsets/
//
// Given an integer array nums of unique elements, return all possible subsets (the power set).
//
// The solution set must not contain duplicate subsets. Return the solution in any order.
//
// Constraints:
//
// - 1 <= nums.length <= 10
// - -10 <= nums[i] <= 10
// - All the numbers of nums are unique.
package subsets

import "slices"

func subsets(nums []int) [][]int {
	// Approach: Build subsets iteratively, appending each number to a copy of every subset found so far.
	return subsets2([][]int{{}}, nums)
}

func subsets2(res [][]int, nums []int) [][]int {
	for _, num := range nums {
		for _, prev := range res {
			res = append(res, append(slices.Clone(prev), num))
		}
	}

	return res
}
