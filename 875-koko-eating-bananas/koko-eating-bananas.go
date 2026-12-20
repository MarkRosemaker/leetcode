// Package kokoeatingbananas is LeetCode problem 875, Koko Eating Bananas.
//
// Return the minimum eating speed at which Koko finishes all banana piles within h hours.
//
// https://leetcode.com/problems/koko-eating-bananas/
//
// Koko loves to eat bananas. There are n piles of bananas, the i^th pile has piles[i] bananas. The guards have gone and will come back in h hours.
//
// Koko can decide her bananas-per-hour eating speed of k. Each hour, she chooses some pile of bananas and eats k bananas from that pile. If the pile has less than k bananas, she eats all of them instead and will not eat any more bananas during this hour.
//
// Koko likes to eat slowly but still wants to finish eating all the bananas before the guards return.
//
// Return the minimum integer k such that she can eat all the bananas within h hours.
//
// Constraints:
//
// - 1 <= piles.length <= 10^4
// - piles.length <= h <= 10^9
// - 1 <= piles[i] <= 10^9
package kokoeatingbananas

import (
	"math"
	"slices"
)

func minEatingSpeed(piles []int, h int) int {
	// Approach: Binary search the eating speed, checking whether each candidate speed finishes all piles within h hours.
	l, r := 1, slices.Max(piles)
	for l < r {
		if mid := (l + r) / 2; canFinish(piles, mid, h) {
			r = mid
		} else {
			l = mid + 1
		}
	}

	return l
}

// canFinish checks if Koko can eat all bananas in h hours with speed k.
func canFinish(piles []int, k, h int) bool {
	for _, pile := range piles {
		h -= int(math.Ceil(float64(pile) / float64(k)))
	}

	return h >= 0
}
