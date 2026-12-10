// Package combinationsum is LeetCode problem 39, Combination Sum.
//
// Return all unique combinations of candidates that sum to target.
//
// https://leetcode.com/problems/combination-sum/
//
// Given an array of distinct integers candidates and a target integer target, return a list of all unique combinations of candidates where the chosen numbers sum to target. You may return the combinations in any order.
//
// The same number may be chosen from candidates an unlimited number of times. Two combinations are unique if the frequency of at least one of the chosen numbers is different.
//
// The test cases are generated such that the number of unique combinations that sum up to target is less than 150 combinations for the given input.
//
// Constraints:
//
// - 1 <= candidates.length <= 30
// - 2 <= candidates[i] <= 40
// - All elements of candidates are distinct.
// - 1 <= target <= 40
package combinationsum

import "slices"

func combinationSum(candidates []int, target int) [][]int {
	// Approach: Use recursion to try each candidate, subtract from target, and check for solutions.
	var res [][]int

	var dp func(start int, combo []int, target int)

	dp = func(start int, combo []int, target int) {
		for i, cand := range candidates[start:] {
			if diff := target - cand; diff == 0 {
				// finish this combination
				res = append(res, slices.Clone(append(combo, cand)))
			} else if diff > 0 {
				dp(start+i, append(combo, cand), diff)
			} // else: we would overshoot with this candidate
		}
	}

	dp(0, nil, target)

	return res
}
