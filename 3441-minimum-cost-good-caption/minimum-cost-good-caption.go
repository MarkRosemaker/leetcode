// Package minimumcostgoodcaption is LeetCode problem 3441, Minimum Cost Good Caption.
//
// Convert a caption into the lexicographically smallest good caption, with every character in runs of at least three, in the fewest operations.
//
// https://leetcode.com/problems/minimum-cost-good-caption/
//
// You are given a string caption of length n. A good caption is a string where every character appears in groups of at least 3 consecutive occurrences.
//
// For example:
//
// - "aaabbb" and "aaaaccc" are good captions.
// - "aabbb" and "ccccd" are not good captions.
//
// You can perform the following operation any number of times:
//
// Choose an index i (where 0 <= i < n) and change the character at that index to either:
//
// - The character immediately before it in the alphabet (if caption[i] != 'a').
// - The character immediately after it in the alphabet (if caption[i] != 'z').
//
// Your task is to convert the given caption into a good caption using the minimum number of operations, and return it. If there are multiple possible good captions, return the lexicographically smallest one among them. If it is impossible to create a good caption, return an empty string "".
//
// Constraints:
//
// - 1 <= caption.length <= 5 * 10^4
// - caption consists only of lowercase English letters.
package minimumcostgoodcaption

import (
	"math"
)

const (
	numChars    int = 'z' - 'a' + 1
	minLenGroup     = 3
)

var chars = func() []byte {
	chars := make([]byte, numChars)

	for i := range numChars {
		chars[i] = byte(i + 'a')
	}

	return chars
}()

func minCostGoodCaption(caption string) string {
	// Approach: Use memoized DP over position, previous character and group length, then rebuild the lexicographically smallest cheapest caption.
	n := len(caption)
	if n < 3 {
		return ""
	}

	// initialize dp array with -1
	dp := make([][numChars + 1][minLenGroup + 1]int, n)
	for i := range n {
		for j := range numChars + 1 {
			for k := range minLenGroup + 1 {
				dp[i][j][k] = -1
			}
		}
	}

	var solve func(pos int, prevChar byte, lenGroup int) int

	solve = func(pos int, prevChar byte, lenGroup int) int {
		// we reached the end
		if pos == n {
			if minLenGroup == lenGroup {
				return 0
			}

			return math.MaxInt // not a valid group
		}

		// check the cache
		if minCost := dp[pos][prevChar-'a'][lenGroup]; -1 < minCost {
			return minCost
		}

		minCost := math.MaxInt
		updateMinCost := func(ch byte, lenGroup int) {
			cost := solve(pos+1, ch, lenGroup)
			if cost == math.MaxInt {
				return
			}

			if cost += diff(caption[pos], ch); cost < minCost {
				minCost = cost
			}
		}

		if prevChar != 0 {
			updateMinCost(prevChar, min(lenGroup+1, minLenGroup))
		}

		if prevChar == 0 || lenGroup == minLenGroup {
			for _, ch := range chars {
				updateMinCost(ch, 1)
			}
		}

		// save result to cache
		dp[pos][prevChar-'a'][lenGroup] = minCost

		return minCost
	}

	res := make([]byte, n)
	lenGroup := 1

	for pos, b := range []byte(caption) {
		minCost := math.MaxInt

		validGroup := lenGroup == minLenGroup
		lenGroup = min(lenGroup+1, minLenGroup)

		if 0 < pos {
			cost := solve(pos+1, res[pos-1], lenGroup) + diff(b, res[pos-1])
			if cost < minCost {
				minCost = cost
				res[pos] = res[pos-1]
			}
		}

		if pos == 0 || validGroup {
			// try out all characters after pos
			for _, ch := range chars {
				cost := solve(pos+1, ch, 1)
				if cost == math.MaxInt {
					continue
				}

				if cost += diff(b, ch); cost < minCost {
					minCost = cost
					res[pos] = ch
				} else if minCost == cost && ch < res[pos] {
					res[pos] = ch
				}
			}
		}

		if pos == 0 || res[pos-1] != res[pos] {
			lenGroup = 1
		}
	}

	return string(res)
}

func diff(a, b byte) int {
	if a < b {
		return int(b - a)
	}

	return int(a - b)
}
