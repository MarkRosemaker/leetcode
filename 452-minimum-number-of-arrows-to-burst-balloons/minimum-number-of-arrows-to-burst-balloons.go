// Package minimumnumberofarrowstoburstballoons is LeetCode problem 452, Minimum Number of Arrows to Burst Balloons.
//
// Return the minimum number of vertical arrows needed to burst all balloons given as horizontal intervals.
//
// https://leetcode.com/problems/minimum-number-of-arrows-to-burst-balloons/
//
// There are some spherical balloons taped onto a flat wall that represents the XY-plane. The balloons are represented as a 2D integer array points where points[i] = [x_start, x_end] denotes a balloon whose horizontal diameter stretches between x_start and x_end. You do not know the exact y-coordinates of the balloons.
//
// Arrows can be shot up directly vertically (in the positive y-direction) from different points along the x-axis. A balloon with x_start and x_end is burst by an arrow shot at x if x_start <= x <= x_end. There is no limit to the number of arrows that can be shot. A shot arrow keeps traveling up infinitely, bursting any balloons in its path.
//
// Given the array points, return the minimum number of arrows that must be shot to burst all balloons.
//
// Constraints:
//
// - 1 <= points.length <= 10^5
// - points[i].length == 2
// - -2^31 <= x_start < x_end <= 2^31 - 1
package minimumnumberofarrowstoburstballoons

import (
	"slices"
)

func findMinArrowShots(points [][]int) int {
	// Approach: Sort balloons by end and shoot at the current end, adding an arrow whenever a balloon starts after it.
	// sort the balloons by end point
	slices.SortFunc(points, func(a, b []int) int { return a[1] - b[1] })

	// shoot an arrow to hit the first balloon
	right := points[0][1] // records end of shooting window
	numArrows := 1

	for _, point := range points[1:] {
		if right < point[0] {
			// shoot an arrow somewhere to hit the current balloon
			// (does not overlap with last arrow)
			right = point[1]
			numArrows++
		}
	}

	return numArrows
}
