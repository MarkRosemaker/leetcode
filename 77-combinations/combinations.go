// Package combinations is LeetCode problem 77, Combinations.
//
// Return all combinations of k numbers chosen from 1 to n.
//
// https://leetcode.com/problems/combinations/
//
// Given two integers n and k, return all possible combinations of k numbers chosen from the range [1, n].
//
// You may return the answer in any order.
//
// Constraints:
//
// - 1 <= n <= 20
// - 1 <= k <= n
package combinations

import (
	"math/big"
	"slices"
)

func combine(n, k int) [][]int {
	// Approach: Backtrack in increasing order, limiting each position's range so enough numbers remain to complete the combination.
	// initialize array of combinations with length of binomial of n and k
	combs := make([][]int, new(big.Int).Binomial(int64(n), int64(k)).Int64())

	i := 0

	var backtrack func(origin []int, start, end int)

	backtrack = func(origin []int, start, end int) {
		if len(origin) == k { // reached desired length, add origin to combinations
			combs[i] = slices.Clone(origin)
			i++
			return
		}

		for num := start; num <= end && num <= n; num++ {
			backtrack(append(origin, num), num+1, end+1)
		}
	}

	backtrack(make([]int, 0, k), 1, n-k+1)

	return combs
}
