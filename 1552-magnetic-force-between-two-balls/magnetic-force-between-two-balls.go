// Package magneticforcebetweentwoballs is LeetCode problem 1552, Magnetic Force Between Two Balls.
//
// Place m balls in baskets so that the minimum distance between any two is as large as possible.
//
// https://leetcode.com/problems/magnetic-force-between-two-balls/
//
// In the universe Earth C-137, Rick discovered a special form of magnetic force between two balls if they are put in his new invented basket. Rick has n empty baskets, the i^th basket is at position[i], Morty has m balls and needs to distribute the balls into the baskets such that the minimum magnetic force between any two balls is maximum.
//
// Rick stated that magnetic force between two different balls at positions x and y is |x - y|.
//
// Given the integer array position and the integer m. Return the required force.
//
// Constraints:
//
// - n == position.length
// - 2 <= n <= 10^5
// - 1 <= position[i] <= 10^9
// - All integers in position are distinct.
// - 2 <= m <= position.length
package magneticforcebetweentwoballs

import (
	"slices"
)

func maxDistance(position []int, m int) int {
	// Approach: Sort the positions and binary search the largest distance at which m balls can be placed greedily.
	slices.Sort(position)

	isValid := func(dist int) bool {
		prev := position[0]
		numBalls := 1
		for _, pos := range position[1:] {
			if pos-prev >= dist {
				// Check if all balls were distributed
				if numBalls++; numBalls == m {
					return true
				}

				prev = pos
			}
		}

		// We can't distribute enough balls
		return false
	}

	l, r := 1, position[len(position)-1]-position[0]
	for l <= r {
		if mid := (l + r) / 2; isValid(mid) {
			l = mid + 1
		} else {
			r = mid - 1
		}
	}

	return l - 1
}
