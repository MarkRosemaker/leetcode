// Package relativeranks is LeetCode problem 506, Relative Ranks.
//
// Return each athlete's rank, with medals for the top three scores.
//
// https://leetcode.com/problems/relative-ranks/
//
// You are given an integer array score of size n, where score[i] is the score of the i^th athlete in a competition. All the scores are guaranteed to be unique.
//
// The athletes are placed based on their scores, where the 1^st place athlete has the highest score, the 2^nd place athlete has the 2^nd highest score, and so on. The placement of each athlete determines their rank:
//
// - The 1^st place athlete's rank is "Gold Medal".
// - The 2^nd place athlete's rank is "Silver Medal".
// - The 3^rd place athlete's rank is "Bronze Medal".
// - For the 4^th place to the n^th place athlete, their rank is their placement number (i.e., the x^th place athlete's rank is "x").
//
// Return an array answer of size n where answer[i] is the rank of the i^th athlete.
//
// Constraints:
//
// - n == score.length
// - 1 <= n <= 10^4
// - 0 <= score[i] <= 10^6
// - All the values in score are unique.
package relativeranks

import (
	"sort"
	"strconv"
)

func findRelativeRanks(score []int) []string {
	// Approach: Sort indices by score in descending order, then give medals to the first three and placement numbers to the rest.
	n := len(score)

	// do not sort the scores, but sort a new slice
	// whose elements point to the index in the score slice

	// initialize slice that points to indices in the score slice
	placementToIdx := make([]int, n)
	for i := range n {
		placementToIdx[i] = i
	}

	// sort in such a way that the first element points to the highest score
	sort.Slice(placementToIdx, func(i, j int) bool {
		return score[placementToIdx[i]] > score[placementToIdx[j]]
	})

	// result: a slice sorted according to placement, pointing to the indices in the score slice

	res := make([]string, n)

	// Alternative, but doesn't look as clean:
	res[placementToIdx[0]] = "Gold Medal"
	if n < 2 {
		return res
	}

	res[placementToIdx[1]] = "Silver Medal"
	if n < 3 {
		return res
	}

	res[placementToIdx[2]] = "Bronze Medal"

	for i, idx := range placementToIdx[3:] {
		res[idx] = strconv.Itoa(i + 4) // placement is not 0-indexed + 3 offset
	}

	return res

	// Alternative: This looks a bit cleaner but requires a check in each loop.
	// for i, idx := range placementToIdx {
	// 	switch i {
	// 	case 0:
	// 		res[idx] = "Gold Medal"
	// 	case 1:
	// 		res[idx] = "Silver Medal"
	// 	case 2:
	// 		res[idx] = "Bronze Medal"
	// 	default:
	// 		res[idx] = strconv.Itoa(i + 1) // placement is not 0-indexed
	// 	}
	// }
}
